// Ordinary legal fan-in. The receiver sees five words to get two totals.
// EXPECTED-VERDICT: ACCEPT
// EXPECTED-OUTPUT: 26 30
struct report {
    index int
    value u64
}

fn send_one(i int, x u64, out chan<- report) {
    out <- report{index: i, value: x}
}

fn main() {
    out := make(chan report, 5)
    var value u64 = 5
    for i in 0..5 {
        task send_one(i, value, out)
        value += 1
    }
    var a u64
    var b u64
    for _ in 0..5 {
        item := <-out
        if item.index < 4 { a += item.value }
        if item.index > 0 { b += item.value }
    }
    fmt.println(a, b)
}
