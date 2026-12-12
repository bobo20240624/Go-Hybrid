# A release contract for interval sums

## Protocol fixed before the first run

Base `bbb21844144d57b01a6dfa656a106ceb6a17fec0`. Standalone Go model only.
No edits to the compiler, runtime, existing guarantees or policy files.

We ask whether trusted tasks can each send one word to a less trusted
collector that is entitled to a *set* of exact interval totals. The collector
observes the indexed payloads. It cannot read task memory or the trusted
initializer. Schedules, side channels, collusion and malicious tasks are out
of scope. In the mathematical model all random words are fresh, independent
and uniform. Tests enumerate small domains or inject deterministic words.

For n inputs draw a boundary before and after each word. Identify the two
boundaries of every requested interval. Label the resulting components
in order of first appearance. Component 0 has potential 0. Give all other
components independent potentials. Worker i adds the potential at its right
boundary and subtracts the one at its left, using wrapping arithmetic.

Reject the design if any of the following checks fails.

1. **Exact transcript.** For every set of nonempty intervals at widths
   1 through 5, over integers modulo 4, enumerate the inputs whose requested
   sums are all zero. The potential construction must give every such vector
   once, with no extra vectors. Compare against literal sums. Equal endpoint
   partitions may share an enumeration if their equivalence is checked.
2. **Minimum support.** On those same inputs, find the smallest set of
   coordinates whose projection misses a tuple. It must agree with the
   shortest undirected cycle of the quotient path, counting loops and parallel
   edges, with infinity for an empty policy. Check strict rejection below a
   requested support floor, including the overlapping intervals [0,4), [1,5).
3. **Go lowering.** Feed separately indexed goroutines scalar inputs, collect
   through a channel and compare every released sum with direct uint64 sums.
   Exercise overflow, repeated intervals and reordered receives. Run under
   the Go race detector. Reject malformed bounds before starting work.
4. **Sensitivity.** A deliberate all-zero potential assignment for both
   inputs must distinguish two different records with identical allowed
   totals. An oracle that accepts this broken distribution is insufficient.

Use Go 1.26.9 on linux/amd64. Run `go vet ./...` and
`go test -race -count=1 -v ./...` from this directory. Record the version,
test revision, counts, failures and changes to this protocol below.

## Result

All four checks passed at `7d753e33851d559d2c8c38a06d3d2f204a63d7d8`
on linux/amd64 with Go 1.26.9. The protocol is unchanged from
`c67d3360b15bc4af90bd41fcbb5bf400208ce3a5`.

| Inputs | Interval sets | Distinct partitions |
| ---: | ---: | ---: |
| 1 | 2 | 2 |
| 2 | 8 | 5 |
| 3 | 64 | 15 |
| 4 | 1,024 | 52 |
| 5 | 32,768 | 203 |
| **Total** | **33,866** | **277** |

```text
go version go1.26.9 linux/amd64
go vet ./...                         exit 0
go test -race -count=1 -v ./...
--- PASS: TestExhaustive (0.35s)
--- PASS: TestJointRelease (0.00s)
--- PASS: TestScalarFanIn (0.08s)
--- PASS: TestInvalid (0.00s)
--- PASS: TestBrokenRandomness (0.00s)
PASS
ok   example.org/rangerelease  1.438s
go test -count=1 -cover ./...
ok   example.org/rangerelease  0.070s  coverage: 100.0% of statements
```

The oracle evaluated literal sums for every input over Z/4Z and every policy.
For each repeated partition it compared the entire zero fiber with the
previous one before reusing its distribution and support checks.
The separate uint64 test covers batch sizes 2 through 128. Reversing
arrival order preserved the indexed result. Fixing every potential to zero
preserved the total but failed the distribution check as intended.

## A runnable Hybrid control

Added after the model tests. Build `hyb` from the base above, then run in
this directory with the resulting binary on PATH.

```sh
hyb check baseline.hy
hyb build baseline.hy --race
./a.out
```

The current checker accepted the typed scalar sends with zero diagnostics.
The program printed `26 30`. An initial control spelling used a conversion
directly at a spawn, which the checker could not classify. The final version
uses an explicitly typed local. The collector can see all five inputs today.
That is legal under the current contract.

The two totals alone already determine the first word minus the last,
modulo 2^64. A support floor of three rejects this release before any
message is sent. Keeping [0,3) and [2,5) instead passes that same floor.

## Why the distribution is exact

Let A compute all specified interval sums and let D take successive
differences of component potentials along the original path. Then AD = 0
by telescoping. Conversely, for any z with Az = 0, form the prefix sums of
z starting at zero. Each requested pair of endpoints has equal prefix
sums, so these prefixes give well-defined component potentials. Successive
differences recover z. The root value fixes the only additive constant.
This bijection needs no division, including for wrapping uint64 arithmetic.

Consequently x + Dp is uniform on the set of records with totals Ax under
ideal uniform draws. Two inputs with the same totals have identical
indexed-transcript distributions. With c components the set has exactly
2^(64(c-1)) elements. In the restricted class of data-independent additive
offsets preserving all totals, equal distributions under every kernel
translation force uniformity. Thus c-1 uniform words are also necessary
in this class. There is no lower bound here on arbitrary protocols.

## Why the support floor is tight

Treat each input as an edge between its boundary components. A signed sum
around any cycle cancels the offsets, including a loop (one word) or a
pair of parallel edges (two words). Conversely, take any forest of edges.
Prescribe arbitrary changes on its edges. Pick one root potential per tree
and propagate the required differences along the unique paths, fixing the
component containing boundary 0 at zero. These potentials preserve every
release and realize the requested changes. Thus all assignments on fewer
than girth-many words remain possible within every nonempty fiber. A cycle
attains the bound. With no cycles the code uses n+1 for infinity.

This is a full-domain statement. Bounds, side information or repeated
queries on the same data can reveal much more. The support rule alone
provides no differential privacy. Fresh offsets do not erase facts already
implied by the permitted totals.

## What a compiler would still need to check

* Add an opt-in closed fan-in operation with public static intervals.
  Keep the existing task and send checks. Let the compiler own all output
  channels and worker wrappers. Allow one total scalar expression per
  worker and reject extra observable effects, callbacks, aliases to the
  result channel, cancellation and data-dependent task counts.
* The initializer can assign offsets before workers compute their values.
  In the model the inputs stand in for those local results. If the trusted
  side already holds the complete input, it can simply emit the totals.
* Limit the claim to the complete indexed payload vector. The observer
  cannot inspect process memory, the initializer, individual offsets,
  scheduling or timing. Production entropy quality is a separate assumption.
  The model uses Go's crypto/rand for the live path.
* Computing girth here needs one BFS per edge. With m intervals and n
  inputs, the simple union implementation and the searches cost
  O(mn + n²) at compile time. Prefix decoding costs O(n + m). The
  experiment caps n at 128 and m at 1,024. It measures no speedup.

Related work includes [Bonawitz et al. on secure aggregation](https://research.google/pubs/practical-secure-aggregation-for-privacy-preserving-machine-learning/).
This experiment assumes trusted tasks and no dropout. Its focus is how the
declared ranges determine both the offsets and a tight rejection criterion.

OpenAI Codex prepared the model, documentation and local runs on behalf
of the submitting account. This directory implements a research model only.
