# Ma'at (PharaohLang)

Ma'at is a Turing-complete programming language written as poems in Egyptian hieroglyphs. Names are spoken breath by breath. Numbers are the silences between names, and each stanza asks two or more silences to be equal.

## Quick start

From this checkout, build with Go 1.22 or later:

```sh
go build -o dist/ ./cmd/maat
./dist/maat --check examples/𓉐/basics/𓂀.maat
./dist/maat examples/𓉐/basics/𓂀.maat
```

On Windows, use `./dist/maat.exe`. The check succeeds silently. The [first poem](examples/𓉐/basics/README.md) prints `𓋹𓍑𓋴` followed by a newline.

## Documentation

- [Getting started](.docs/getting-started.md) · [Example poems](.docs/examples.md) · [Language specification](.docs/language.md)
- [Installation](.docs/installation.md) · [Releases](.docs/releases.md) · [Changelog](.docs/CHANGELOG.md) · [Benchmarks](.docs/benchmarks.md)
