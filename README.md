# Ma'at (PharaohLang)

Ma'at is a Turing-complete programming language written as poems in Egyptian hieroglyphs. Names are spoken breath by breath, and numbers are the silences between them. A program has one kind of sentence, which says that one silence is like another:

```text
𓏇𓇋𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺    Like the silence of sun, sun, sun
𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺         is the silence of sun, sun.
```

The next sunrise waits as long as the last two silences together, so the silences are the [Fibonacci numbers](examples/𓉐/fibonacci/README.md).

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
