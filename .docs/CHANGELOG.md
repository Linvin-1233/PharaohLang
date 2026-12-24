# Changelog

## Unreleased

Ma'at is now a language of names, breaths and silences. Its words still come from
spell 125 of the Book of the Dead, but what they compute is new. Programs written
for earlier versions are incompatible with the [redesigned language](language.md).
The bit tape, registers, file calls, text and TCP streams, and language test
suites have been removed. [v0.1.0-alpha.1] is the last release with those features.

## [v0.1.0-alpha.1] - 2026-12-21

First public alpha release of Ma'at (PharaohLang). This is an experimental prerelease; language syntax and CLI behavior may change before a stable release.

### Added

- A standalone `maat` CLI containing compilation checks (`maat --check <file.maat>`) and interpretation (`maat <file.maat>`).
- Hieroglyphic verse programs with a bit tape, arbitrary-precision integer registers, conditions, loops, file modules, text/TCP streams and language test suites.
- Downloadable binaries for Windows, Linux and macOS on amd64 and arm64, with SHA-256 checksums. Prebuilt binaries need no Go or C compiler.
- Automated formatting, vet, tests, builds and smoke checks, with tag-triggered release publishing.
- Documentation for PATH installation, source installation, upgrades and removal.
- User-local Shell and PowerShell installers with automatic OS/CPU selection, archive verification and idempotent PATH setup; no Go, MSI or administrator privileges needed.

### Limitations

- Compilation validates and builds the language's in-memory representation; this release does not add native-code generation for `.maat` programs.
- Windows and macOS executables are not code-signed or notarized. Checksums detect download corruption, not publisher identity.
- Not all six OS/CPU combinations are runtime-tested. Only run trusted Ma'at programs; compilation checks are not a sandbox.
- Source installation requires Go 1.22 or later and `go install ./cmd/maat` from a checkout. Remote `go install ...@latest` is not supported by the current module path.

See the [installation guide](https://github.com/Linvin-1233/PharaohLang/blob/v0.1.0-alpha.1/.docs/installation.md) for downloads, checksum verification and PATH setup.

[v0.1.0-alpha.1]: https://github.com/Linvin-1233/PharaohLang/releases/tag/v0.1.0-alpha.1
