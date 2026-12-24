# Compiler and interpreter benchmarks

From the repository root:

```sh
go test ./internal/maat -run '^$' -bench . -benchmem -count 3
```

[The benchmarks](../internal/maat/benchmark_test.go) separate compilation
from recitation. Compilation reads the examples into memory before timing
lexing, parsing and validation. Recitation starts from a compiled poem,
reads input from memory and sends output to a discard writer. Neither
benchmark includes process startup or terminal rendering.

## Measurements

Medians of three runs on Linux amd64 with Go 1.27.2, AMD Ryzen 9 9900X.

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Compile Fibonacci | 3,564 | 7,296 | 69 |
| Compile primes | 9,866 | 22,920 | 184 |
| Compile temple offerings | 9,036 | 21,896 | 169 |
| Recite Fibonacci | 6,773 | 12,528 | 214 |
| Recite primes up to 30 | 432,697 | 274,689 | 4,925 |
| Recite six temple offerings | 24,827 | 23,800 | 358 |
| Recite the six-way sort | 1,925 | 8,232 | 69 |
| Skip 10³⁰ silent breaths | 890 | 5,056 | 24 |

The last workload measures and writes the length of a silence of 10³⁰
breaths. The interpreter jumps over the gap in the recitation and the gap
before writing.
