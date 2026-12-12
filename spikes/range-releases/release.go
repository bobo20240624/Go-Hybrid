// Package release models a closed, one-batch compiler lowering.
// Its observer sees indexed words only. This is not process isolation.
package release

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

type interval struct{ lo, hi int } // half-open

type plan struct {
	ranges []interval
	vertex []int // boundary -> component, first boundary always 0
	words  int   // one fresh word per component except 0
	floor  int   // minimum support, n+1 denotes infinity
}

// compile bounds this quadratic research model, including its output count.
func compile(n int, ranges []interval, minSupport int) (plan, error) {
	if n < 1 || n > 128 || len(ranges) > 1024 || minSupport < 1 || minSupport > n+1 {
		return plan{}, fmt.Errorf("unsupported batch or support bound")
	}
	parent := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	root := func(i int) int {
		for parent[i] != i {
			i = parent[i]
		}
		return i
	}
	for _, r := range ranges {
		if r.lo < 0 || r.lo >= r.hi || r.hi > n {
			return plan{}, fmt.Errorf("invalid range [%d,%d)", r.lo, r.hi)
		}
		parent[root(r.lo)] = root(r.hi)
	}

	v := make([]int, n+1)
	ids := make(map[int]int)
	for i := range v {
		u := root(i)
		if _, ok := ids[u]; !ok {
			ids[u] = len(ids)
		}
		v[i] = ids[u]
	}
	g := girth(v)
	if g < minSupport {
		return plan{}, fmt.Errorf("joint release has support %d, need %d", g, minSupport)
	}
	return plan{append([]interval(nil), ranges...), v, len(ids) - 1, g}, nil
}

// For each edge, close the shortest return path excluding that edge ID.
// Distinct parallel edges matter even when their endpoints coincide.
func girth(v []int) int {
	type arc struct{ to, id int }
	adj := make([][]arc, len(v))
	for i, a := range v[:len(v)-1] {
		b := v[i+1]
		adj[a] = append(adj[a], arc{b, i})
		adj[b] = append(adj[b], arc{a, i})
	}
	best := len(v)
	dist := make([]int, len(v))
	for i, a := range v[:len(v)-1] {
		for j := range dist {
			dist[j] = -1
		}
		dist[a] = 0
		q := []int{a}
		for len(q) > 0 {
			u := q[0]
			q = q[1:]
			if u == v[i+1] {
				best = min(best, dist[u]+1)
				break
			}
			for _, e := range adj[u] {
				if e.id != i && dist[e.to] < 0 {
					dist[e.to] = dist[u] + 1
					q = append(q, e.to)
				}
			}
		}
	}
	return best
}

func (p plan) delta(i int, potential []uint64) uint64 {
	return potential[p.vertex[i+1]] - potential[p.vertex[i]]
}

type msg struct {
	i       int
	payload uint64
}

// In this model, only the trusted initializer holds all potentials.
// The test seam lets us force an exact finite sample space.
func (p plan) send(x []uint64) ([]uint64, error) {
	return p.sendWith(x, func() uint64 {
		var b [8]byte
		rand.Read(b[:])
		return binary.LittleEndian.Uint64(b[:])
	})
}

func (p plan) sendWith(x []uint64, draw func() uint64) ([]uint64, error) {
	if len(x)+1 != len(p.vertex) {
		return nil, fmt.Errorf("unexpected input length")
	}
	pot := make([]uint64, p.words+1)
	for i := 1; i < len(pot); i++ {
		pot[i] = draw()
	}
	ch := make(chan msg, len(x))
	for i, word := range x {
		go func(i int, word, offset uint64, out chan<- msg) {
			out <- msg{i, word + offset}
		}(i, word, p.delta(i, pot), ch)
	}
	return receive(len(x), ch), nil
}

func receive(n int, ch <-chan msg) []uint64 {
	y := make([]uint64, n)
	for range y {
		m := <-ch
		y[m.i] = m.payload
	}
	return y
}

func (p plan) collect(y []uint64) []uint64 {
	prefix := make([]uint64, len(y)+1)
	for i, z := range y {
		prefix[i+1] = prefix[i] + z
	}
	out := make([]uint64, len(p.ranges))
	for i, r := range p.ranges {
		out[i] = prefix[r.hi] - prefix[r.lo]
	}
	return out
}
