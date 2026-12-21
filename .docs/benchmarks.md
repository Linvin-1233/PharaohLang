# Compiler, interpreter and I/O benchmarks

## Run the Go benchmarks

From the repository root, run the tests and then collect timing and allocation data.

```sh
go test ./...
go test ./internal/maat/... ./examples -run '^$' -bench . -benchmem -count 5
```

Replace the dot after `-bench` with a benchmark name to measure one group.

| Benchmark | Measured work |
| --- | --- |
| [BenchmarkCompiler](../internal/maat/compiler/compile_bench_test.go) | Scan generated sources, parse prebuilt tokens or compile from source to AST |
| [BenchmarkCompileExamples](../examples/examples_test.go) | Compile the example sources from memory |
| [BenchmarkInterpret](../internal/maat/maat_test.go) | Execute precompiled transfer and unary programs, plus [example workloads](../examples/examples_test.go), with buffered output sent to a discard writer |
| [BenchmarkSortOutput](../examples/examples_test.go) | Execute three sorts and check the complete unary output |
| [BenchmarkIO](../internal/maat/io_bench_test.go) | Read decimal fields from files or produce and verify buffered output |

Compare medians on the same host and Go version. Divide ns/op by 1,000 for microseconds or 1,000,000 for milliseconds. The Go benchmarks exclude process startup.

## Historical measurements

The following measurements used Go 1.27.0 on Windows amd64. They record earlier optimization work. Timings depend on the machine and build.

### CLI startup and execution

Each invocation started a new process and included reading the source, compiling, running and collecting output. The table shows medians of three runs, each with three warm-ups and 11 timed invocations per workload.

| CLI task | Go (ms) |
| --- | ---: |
| Check the first spell | 13.34 |
| Tape sort | 13.77 |
| Procession sort | 13.83 |
| Temple offerings, 100,000 integers | 20.60 |

### Input and output

The table shows medians of three rounds per build. The in-process benchmarks used Go's `testing.B` to calibrate repetitions.

- Each read opened and closed a file. Small integers cycled through 0–9999. Large integers repeated 18446744073709551617. A single space separated fields, and the file ended at the last digit.
- Warm output used a precompiled program and a reusable byte buffer. Each run read `100000` from a string, executed the program and checked the output byte for byte.
- Pipe measurements included process startup, compilation, stdin, execution, stdout and output verification. They excluded terminal rendering.

| Workload | Go before (ms) | Go after (ms) |
| --- | ---: | ---: |
| Read 200k small integers | 4.98 | 3.41 |
| Read 50k 20-digit integers | 13.37 | 3.37 |
| Warm, 100k strokes | 0.027 | 0.015 |
| Warm, 100k decimal lines | 13.59 | 4.27 |
| Pipe, 100k strokes | 13.74 | 15.73 |
| Pipe, 100k decimal lines | 29.89 | 18.03 |

The stroke pipe result varied with process startup. A second check alternating
the two Go executables per invocation (three rounds, 31 timed invocations per
binary after three warm-ups) gave 15.72 ms before and 15.56 ms after.
There was no consistent speedup for this pipe workload.

Allocations per file of 50k large integers dropped from 100,008 to 5.
For 100k decimal lines, allocations per warm run fell from 200,006 to 3.

The CPU profile showed repeated byte reads and a second decimal scan in
`math/big`. The allocation profile also pointed to formatting each line as
a string. The revised reader consumes buffered bytes in groups of up to 18
decimal digits, using arbitrary precision for additional groups. The writer
formats unsigned 64-bit values directly into the output buffer and falls back
to `big.Int.Append` for larger values.

| Experiment | Observation |
| --- | --- |
| Group digits but keep calling `ReadByte` | Large input took 7.59 ms, but small input took 5.47 ms. Switched to scanning the bytes already buffered. |
| Use a 16 KiB writer | A full batch of strokes also occupies 16 KiB. Buffering that batch cost an extra copy. Kept an 8 KiB writer so full batches can pass straight through. |
| Reuse the 64 KiB input buffer | Warm runs avoid a fresh 64 KiB allocation. Readers are acquired only on the first input operation and detached before reuse. |

### Compiler

Each invocation compiled the same sources in memory, including validation. Startup, file reads, fixture construction and AST execution were excluded. No results were cached.

The table shows medians of five rounds. The two Go builds ran in reverse order on alternate rounds.

| Input | Go before (µs) | Go after (µs) | Go allocations before → after |
| --- | ---: | ---: | ---: |
| Nine examples together | 88.72 | 33.51 | 225 → 27 |
| Tape sort body × 64 | 2,899.41 | 1,091.19 | 2,975 → 7 |
| Register sort body × 600 | 2,818.64 | 1,213.33 | 5,429 → 12 |
| Literal with 100,000 strokes | 1,206.80 | 25.83 | 2 → 1 |

Use `-bench BenchmarkCompiler` to include separate lexer and parser timings. The current compiler benchmarks generate their own tape and register workloads. The historical numbers above used repeated example bodies, so the two sets of timings are not directly comparable.
The parser benchmark reuses the tokens of each input without modifying them.

| Experiment | Observation |
| --- | --- |
| Compare a stroke run with itself shifted by one UTF-8 stroke | Long literal compilation fell from about 1,195 to 26 µs in the first measurement. |
| Reserve only the outer statement slice | Still over 2,900 allocations on tape sort. Replaced with per-block sizing and a shared backing array. |
| Reserve each block separately within that array | Tape and register sorts fell to 23 and 26 allocations before further changes. |
| Keep each offering in a separate token with its original line | Removing the slice field from all tokens cut scan allocations for the examples from 33,552 to 14,720 bytes. |
| Use local scratch buffers, delay error formatting and avoid token copies | Compiling all nine examples took 27 allocations and about 32 KiB. |
| Pool token buffers between calls | Large inputs used less temporary memory, but speed gains were inconsistent. Kept local buffers. |

### Interpreter with verified output

Each program was compiled before timing. Each invocation started with empty machine state, collected the result in a new string and checked it against the unary encoding of 0, 1, 2, 2, 4, 5. The results are medians of five rounds and exclude startup, file access and terminal rendering.

| Program | Go (µs) |
| --- | ---: |
| Tape sort | 15.708 |
| Register sort | 0.730 |
| Procession sort | 0.853 |

### Go optimization measurements

Use `go test ./internal/maat ./examples -run '^$' -bench BenchmarkInterpret -benchmem -benchtime=300ms`
for allocation measurements. This benchmark discards output after the Go
writer buffers it. The table compares five-run medians on the same fixtures
before and after optimization. The prior version used integer map keys for
ordinary tape positions and already allocated stdin buffers lazily.

| Workload | Before (µs) | After (µs) | Allocations per run |
| --- | ---: | ---: | ---: |
| Tape sort | 37.482 | 14.372 | 26 → 1 |
| Register sort | 1.792 | 0.657 | 38 → 7 |
| Procession sort | 2.330 | 0.796 | 60 → 8 |
| Temple offerings, 10,000 integers | 675.211 | 670.744 | 27 → 13 |
| Transfer 10,000 units | 1.063 | 0.282 | 20 → 6 |
| Unary output, 100,000 strokes | 1.721 | 0.667 | 17 → 3 |

The change in the temple offerings run time was within measurement noise.

| Incremental change | Observed effect |
| --- | --- |
| Store register values together and keep literal operands local | Procession sort allocations fell from 60 to 17 |
| Pack 256 cells around the tape origin | Tape sort fell from about 38 to 19 µs |
| Separate movement at int64 boundaries | Tape sort fell to about 16 µs |
| Reserve eight frames for shallow programs | Tape sort allocations fell from 7 to 3 |
| Avoid copying small values on unary output | Register sort allocations fell from 14 to 9 |
| Reuse output buffers across calls | Register sort memory fell from 1,168 to 80 bytes per run |
