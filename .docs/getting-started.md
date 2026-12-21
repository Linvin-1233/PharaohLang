# Getting started

To use `maat` from any directory without building it yourself, see [installation](installation.md) for prebuilt downloads and PATH setup.

## Build and run

From the repository root, use Go 1.22 or later to build the standalone executable.

```sh
go build -o dist/ ./cmd/maat
./dist/maat --check examples/𓉐/basics/𓂀.maat
./dist/maat examples/𓉐/basics/𓂀.maat
```

In PowerShell, run the same build command and use the Windows executable.

```powershell
./dist/maat.exe --check examples/𓉐/basics/𓂀.maat
./dist/maat.exe examples/𓉐/basics/𓂀.maat
```

You can also run the first example directly with `go run ./cmd/maat examples/𓉐/basics/𓂀.maat`. Run `go test ./...` to test the CLI, compiler and interpreter.

## First spell

In [examples/𓉐/basics/𓂀.maat](../examples/𓉐/basics/𓂀.maat), line four flips the current bit and line five emits `𓏺`.

```
𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦
𓆓𓂧𓌃𓇋𓈖𓏌𓅱𓀀
𓇋𓈖𓆓𓁷𓎡𓊹𓉻𓎟𓐙𓂝𓏏𓏭𓁦𓁦
𓂜𓋴𓌳𓄿𓀀
𓂜𓋴𓂋𓅓𓁿𓀀
𓇋𓅱𓀀𓃂𓎡𓅱𓇋
𓇋𓅱𓀀𓃂𓎡𓅱𓇋
𓇋𓅱𓀀𓃂𓎡𓅱𓇋
𓇋𓅱𓀀𓃂𓎡𓅱𓇋
```

The first three lines introduce the spell. The tape starts with every bit set to zero. Swap lines four and five in a local copy to emit `𓂜` before flipping the bit. The last four lines repeat the declaration of purity.

## Write a spell

Use a hieroglyphic file name ending in `.maat`. Save the source as UTF-8 without a byte order mark. Write one verse per line and omit spaces, punctuation and blank lines. Git tracks `.maat` files in the topic folders under `examples/𓉐/` and ignores local programs elsewhere.

Keep the first three lines and choose one body form.

- For a [bit tape](language.md#body), replace lines four and five with one or more denials.
- For [named registers](language.md#named-registers), open with “I know your name”, write the register operations and close with the denial about the scales.

Finish with four purity verses or one [verse marked for four recitations](language.md#structure). See the [examples](examples.md) for complete programs.

To [call another file](language.md#calling-another-file), put both files in the same folder and write a verse such as `𓆓𓂧𓌃𓈖𓏻` to call `𓏻.maat`. The [three-file example](../examples/𓉐/modules/README.md) shows how to share a result across calls.

## Command line

```text
maat [--check] <file.maat>
```

The [loader and compiler](language.md#compiler-and-runtime) check the entire spell and its dependencies before execution. With `--check`, the CLI exits silently on success without executing the program, reading stdin or opening a socket. Errors go to stderr with exit status 1. Source positions count lines and columns from one.

Hieroglyphic output has no trailing newline. Decimal output uses one line per integer. Programs that read decimal input expect nonnegative integers separated by ASCII whitespace. An [HTTP program](examples.md#weighing-the-heart-over-http) prints its local address and serves requests until interrupted.

## Compatibility

The earlier dialect used built-in functions and a language mapping file. The current compiler accepts only the [verse syntax](language.md).
