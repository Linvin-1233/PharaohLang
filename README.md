# Ma'at (PharaohLang)

Ma'at is a Turing-complete programming language written as poems in Egyptian hieroglyphs, in the words of spell 125 of the *Book of the Dead*, the judgement in the Hall of the Two Truths.

Names are spoken breath by breath, and numbers are the silences between them. Each stanza is a pair of scales. The heart is a silence that has been heard, and the feather is a silence that must weigh the same:

```text
𓄣𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺𓍹𓇳𓍺    The heart: the silence of sun, sun, sun
𓆄𓎼𓂋𓀁𓈖𓍹𓇳𓍺𓍹𓇳𓍺         The feather: the silence of sun, sun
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
