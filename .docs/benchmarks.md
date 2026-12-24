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
| Compile Fibonacci | 2,919 | 7,168 | 67 |
| Compile primes | 8,989 | 22,792 | 182 |
| Compile temple offerings | 8,332 | 21,768 | 167 |
| Recite Fibonacci | 6,750 | 12,976 | 218 |
| Recite primes up to 30 | 430,007 | 275,138 | 4,929 |
| Recite six temple offerings | 24,847 | 24,584 | 365 |
| Recite the six-way sort | 1,951 | 8,344 | 70 |
| Skip 10³⁰ silent breaths | 929 | 5,280 | 26 |

The last workload measures and writes the length of a silence of 10³⁰
breaths. The interpreter jumps over the gap in the opening and the gap
before writing.
