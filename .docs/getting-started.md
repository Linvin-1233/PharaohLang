# Getting started

## Build and run

From the repository root, build the standalone executable with Go 1.22 or later:

```sh
go build -o dist/ ./cmd/maat
./dist/maat --check examples/𓉐/basics/𓂀.maat
./dist/maat examples/𓉐/basics/𓂀.maat
```

On Windows, use `./dist/maat.exe`. See [installation](installation.md) for
adding `maat` to your PATH or downloading a tagged release.

## First poem

The [first poem](../examples/𓉐/basics/README.md) speaks the eye in breath 0.
The stanza says that Thoth writes a blessing after a silence of zero breaths:
he writes in breath 1.

```text
𓄂𓏏𓂝𓅓𓍹𓂀𓍺

𓏇𓇋𓎼𓂋𓀁𓈖𓄤
𓎼𓂋𓀁𓈖𓍹𓂀𓍺𓏞𓁟𓂋𓆓𓂧𓋹𓍑𓋴

𓇋𓅱𓆑𓊪𓅱
```

The output is `𓋹𓍑𓋴` followed by a newline. In a copy, replace the signs
after `𓂋𓆓𓂧` to change what Thoth writes, or replace `𓄤` with `𓏼` to
make the silence three breaths long.

## Write a poem

Save the source as UTF-8 without a byte order mark. Use a hieroglyphic file
stem and the `.maat` extension. Write one verse per line with no spaces.
A poem begins with an [opening](language.md#opening), continues with stanzas
and ends with a [colophon](language.md#structure). A stanza begins with a
[likeness](language.md#likeness) followed by one or more
[answers](language.md#answers). Blank lines may separate stanzas.

Keep local experiments outside `examples/` so changes leave the examples
used by the tests intact. See the [example poems](examples.md) for more ways
to use names and silences.

## Command line

```text
maat [--check] <file.maat>
```

`--check` validates the whole poem and exits silently on success without
reading standard input. Errors go to standard error with exit status 1.
Source positions count lines and hieroglyphs from 1.

A poem can [hear](language.md#hearing) nonnegative numbers in decimal digits
or hieroglyphic numerals, separated by whitespace. When Thoth
[writes](language.md#writing), each breath with output produces one line:
numbers use hieroglyphic numerals and writings in the same breath share the
line, separated by single spaces.
