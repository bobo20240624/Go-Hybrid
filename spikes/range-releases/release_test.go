package release

import (
	"fmt"
	"math/bits"
	"slices"
	"testing"
)

// The oracle represents a vector of n residues modulo 4 by 2n bits.
// No component, prefix or graph operations are used to construct a fiber.
func zeroIntervals(x int, all []interval) int {
	zero := 0
	for j, r := range all {
		sum := 0
		for i := r.lo; i < r.hi; i++ {
			sum += x >> (2 * i) & 3
		}
		if sum%4 == 0 {
			zero |= 1 << j
		}
	}
	return zero
}

func missingProjection(n int, fiber []int) int {
	best := n + 1
	for set := 1; set < 1<<n; set++ {
		size := bits.OnesCount(uint(set))
		if size >= best {
			continue
		}
		mask := 0
		for i := range n {
			if set&(1<<i) != 0 {
				mask |= 3 << (2 * i)
			}
		}
		seen := make(map[int]bool)
		for _, x := range fiber {
			seen[x&mask] = true
		}
		if len(seen) < 1<<(2*size) {
			best = size
		}
	}
	return best
}

func noise(p plan) []int {
	n := len(p.vertex) - 1
	out := make([]int, 1<<(2*p.words))
	pot := make([]uint64, p.words+1)
	for code := range out {
		for j := range p.words {
			pot[j+1] = uint64(code >> (2 * j) & 3)
		}
		for i := range n {
			out[code] |= int(p.delta(i, pot)&3) << (2 * i)
		}
	}
	slices.Sort(out)
	return out
}

func TestExhaustive(t *testing.T) {
	for n := 1; n <= 5; n++ {
		var all []interval
		for i := range n {
			for j := i + 1; j <= n; j++ {
				all = append(all, interval{i, j})
			}
		}
		zero := make([]int, 1<<(2*n))
		for x := range zero {
			zero[x] = zeroIntervals(x, all)
		}
		cache := make(map[string][]int)
		policies := 1 << len(all)
		fiber := make([]int, 0, len(zero))
		for schedule := 0; schedule < policies; schedule++ {
			var ranges []interval
			for j, r := range all {
				if schedule&(1<<j) != 0 {
					ranges = append(ranges, r)
				}
			}
			p, err := compile(n, ranges, 1)
			if err != nil {
				t.Fatal(err)
			}
			fiber = fiber[:0]
			for x, z := range zero {
				if z&schedule == schedule {
					fiber = append(fiber, x)
				}
			}
			key := fmt.Sprint(p.vertex)
			old, ok := cache[key]
			if ok {
				if !slices.Equal(fiber, old) {
					t.Fatalf("inequivalent policies at %v", ranges)
				}
				continue
			}
			cache[key] = slices.Clone(fiber)
			if got := noise(p); !slices.Equal(got, fiber) {
				t.Fatalf("noise multiset differs from fiber at %v", ranges)
			}
			g := missingProjection(n, fiber)
			if g != p.floor {
				t.Fatalf("%v: oracle %d, computed %d", ranges, g, p.floor)
			}
			if _, err := compile(n, ranges, g); err != nil {
				t.Fatal(err)
			}
			if g <= n {
				if _, err := compile(n, ranges, g+1); err == nil {
					t.Fatalf("admitted %v at %d", ranges, g+1)
				}
			}
		}
		t.Logf("n=%d, policies=%d, distinct partitions=%d", n, policies, len(cache))
	}
}

func TestJointRelease(t *testing.T) {
	for _, tc := range []struct {
		ranges []interval
		floor  int
	}{
		{nil, 6},
		{[]interval{{0, 5}}, 5},
		{[]interval{{0, 3}, {2, 5}}, 3},
		{[]interval{{0, 4}, {1, 5}}, 2},
		{[]interval{{0, 3}, {0, 4}}, 1},
	} {
		p, err := compile(5, tc.ranges, 1)
		if err != nil || p.floor != tc.floor {
			t.Fatalf("ranges=%v got %d, err=%v", tc.ranges, p.floor, err)
		}
	}
	if _, err := compile(5, []interval{{0, 4}, {1, 5}}, 3); err == nil {
		t.Fatal("two four-word releases identify a two-word difference")
	}
}

func TestScalarFanIn(t *testing.T) {
	for n := 2; n <= 128; n++ {
		ranges := []interval{{0, n}, {1, n}, {0, n - 1}, {1, n}}
		p, err := compile(n, ranges, 1)
		if err != nil {
			t.Fatal(err)
		}
		x := make([]uint64, n)
		for i := range x {
			x[i] = ^uint64(i*i + 7)
		}
		y, err := p.send(x)
		if err != nil {
			t.Fatal(err)
		}
		ch := make(chan msg, n)
		for i := n - 1; i >= 0; i-- {
			ch <- msg{i, y[i]}
		}
		if !slices.Equal(receive(n, ch), y) {
			t.Fatal("reversed receive order")
		}
		sums := p.collect(y)
		for j, r := range ranges {
			var want uint64
			for _, z := range x[r.lo:r.hi] {
				want += z
			}
			if sums[j] != want {
				t.Fatalf("n=%d r=%v: got %d, want %d", n, r, sums[j], want)
			}
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, r := range []interval{{-1, 1}, {2, 1}, {0, 0}, {4, 6}} {
		if _, err := compile(5, []interval{r}, 1); err == nil {
			t.Fatalf("accepted %v", r)
		}
	}
	for _, b := range [][2]int{{0, 1}, {129, 2}, {3, 0}, {3, 5}} {
		if _, err := compile(b[0], nil, b[1]); err == nil {
			t.Fatalf("accepted %v", b)
		}
	}
	if _, err := compile(5, make([]interval, 1025), 1); err == nil {
		t.Fatal("too many intervals")
	}
	p, err := compile(5, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.sendWith(nil, func() uint64 { t.Fatal("early draw"); return 0 }); err == nil {
		t.Fatal("bad length")
	}
}

// Compare whole distributions, not just whether the requested totals decode.
func TestBrokenRandomness(t *testing.T) {
	p, err := compile(2, []interval{{0, 2}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	distribution := func(x []uint64, broken bool) []int {
		var out []int
		for v := range 4 {
			y, err := p.sendWith(x, func() uint64 {
				if broken {
					return 0
				}
				return uint64(v)
			})
			if err != nil {
				t.Fatal(err)
			}
			if p.collect(y)[0] != 3 {
				t.Fatal("wrong sum")
			}
			out = append(out, int(y[0]&3)+4*int(y[1]&3))
		}
		slices.Sort(out)
		return out
	}
	a, b := []uint64{1, 2}, []uint64{2, 1}
	for _, broken := range []bool{false, true} {
		if slices.Equal(distribution(a, broken), distribution(b, broken)) == broken {
			t.Fatalf("distribution check, broken=%t", broken)
		}
	}
}
