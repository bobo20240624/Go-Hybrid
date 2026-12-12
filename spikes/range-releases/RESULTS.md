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
