# Ma'at (PharaohLang)

Ma'at is a programming language written in Egyptian hieroglyphs. Each line is a verse modeled on spell 125A of the *Book of the Dead*. A program operates on a bit tape or on integer registers named for deities.

## Quick start

Use the [command-line installer](.docs/installation.md#command-line-installation) or download a standalone executable from [Releases](https://github.com/Linvin-1233/PharaohLang/releases) to use `maat` from any directory. Prebuilt releases need no Go installation.

Build the [compiler and interpreter](.docs/language.md#compiler-and-runtime) with Go 1.22 or later. They use only the Go standard library.

```sh
go build -o dist/ ./cmd/maat
./dist/maat --check examples/𓉐/basics/𓂀.maat
./dist/maat examples/𓉐/basics/𓂀.maat
go test ./...
```

On Windows, use `./dist/maat.exe`. The check succeeds silently. The program prints `𓏺` without a trailing newline.

## Documentation

- [Getting started](.docs/getting-started.md) explains the first program, file names and CLI options.
- [Installation](.docs/installation.md) covers downloads, PATH setup and source installation; [CI and releases](.docs/releases.md) explains publishing.
- [Changelog](.docs/CHANGELOG.md) tracks releases and compatibility notes.
- [Examples](.docs/examples.md) covers loops, Fibonacci numbers, bubble sort and temple offerings.
- [Calling another file](.docs/language.md#calling-another-file) · [Three-file example](examples/𓉐/modules/README.md)
- [HTTP server](examples/𓉐/http/𓄣𓆄.maat) · [Run and test the service](.docs/examples.md#weighing-the-heart-over-http)
- [Language specification](.docs/language.md) defines the verses, register operations and validation rules.
- [Benchmarks](.docs/benchmarks.md) covers the Go benchmarks and historical performance results.
