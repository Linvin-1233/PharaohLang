# CI/CD and distribution specification

Status: Approved for implementation.

## Objective

Use GitHub Actions to test and build Ma'at, and publish downloadable executables when a version tag is pushed. Users should be able to install `maat` on their PATH and run it without Go.

The existing `cmd/maat` command includes both compilation checks and interpretation. Distribute this single command, not separate compiler and interpreter executables. This does not add a native-code backend or change the language.

## Stack and project structure

- Keep Go 1.22 compatibility and the standard-library-only implementation.
- Keep `module maat`; do not migrate imports just to support remote `go install`.
- Put CI and release workflows in `.github/workflows/`.
- Keep the language implementation in `internal/maat` and the CLI in `cmd/maat` unchanged.
- Document installation and release maintenance in English under `.docs/`, with concise README links.

## Build and verification commands

```sh
gofmt -l cmd internal scripts
go vet ./...
go test ./...
go build -o dist/ ./cmd/maat
./dist/maat --check examples/𓉐/basics/𓂀.maat
./dist/maat examples/𓉐/basics/𓂀.maat
```

The formatting gate fails if `gofmt -l` reports any files. On Windows, use `./dist/maat.exe`. The check command must succeed silently; execution must print `𓏺` without a trailing newline.

## Pipeline contract

### Continuous integration

- Run on pull requests and branch pushes, and allow reuse by the release workflow.
- Test, vet, build and smoke-test on Linux, Windows and macOS with stable Go.
- Also verify the minimum supported Go 1.22 version on Linux.
- Make successful CI builds downloadable as Actions artifacts. Release assets remain the recommended distribution channel.
- Fail on formatting, vet, test, build or smoke-test errors; do not skip or weaken existing tests.

### Releases

- Trigger on version tags such as `v0.1.0`, with optional prerelease suffixes such as `v0.1.0-rc.1`.
- Require successful CI for the tagged commit before publishing.
- Build with Go and `CGO_ENABLED=0` for all six combinations of `linux`, `darwin`, `windows` and `amd64`, `arm64`.
- Package Unix executables as `.tar.gz` and Windows executables as `.zip`, named `maat_<tag>_<os>_<arch>.<extension>`.
- Publish all archives and a SHA-256 checksum manifest to GitHub Releases. Mark prerelease tags as prereleases.
- Grant read-only repository permissions by default; grant release-write permissions only to the publishing job. Do not require a personal access token.
- Do not publish a public release with only some of the expected assets.

## Installation contract

- Explain how to choose an archive for the user's OS and CPU and verify its checksum.
- Linux/macOS: install into a PATH directory, documenting both a user-local option and `/usr/local/bin`.
- Windows: extract `maat.exe` to a stable directory and add it to the user's PATH; no administrator privileges required.
- Also document `go install ./cmd/maat` from a cloned checkout and how to add `GOBIN` or the default Go binary directory to PATH.
- Explain upgrade and uninstall steps. Do not claim `go install github.com/Linvin-1233/PharaohLang/cmd/maat@latest` works with the current module path.

### Approved command-line installer extension

- Publish `scripts/install.sh` and `scripts/install.ps1` as release assets, alongside the six archives, and include both scripts in the checksum manifest.
- Require an explicit version tag, including prerelease tags; do not rely on GitHub's Latest endpoint, which excludes prereleases.
- Detect the native OS/CPU, download only from the fixed repository's HTTPS release URLs, and verify the exact archive checksum before changing the installation.
- Install only the executable into `$HOME/.local/bin` or `%LOCALAPPDATA%\Programs\maat\bin`, without Go, administrator privileges or machine-wide settings.
- Configure the current user's Bash/Zsh/POSIX shell startup files or Windows user PATH idempotently. Offer `--no-path` / `-NoPath` for manual configuration and isolated tests.
- Do not evaluate downloaded text or arbitrary archive paths. Refuse missing/duplicate checksum entries, unexpected archive entries, unsupported platforms and invalid versions. A failed verification must preserve an existing installation.
- Document download-and-review commands rather than piping remote scripts into a shell. Explain that unsigned scripts must follow the user's execution policy and that checksums are not publisher signatures.
- Exercise installers with offline fixtures and isolated homes on hosted CI. Keep application dependencies and compiler/CLI behavior unchanged.

## Style and boundaries

Use descriptive workflow step names and explicit commands, for example:

```yaml
- name: Test compiler and interpreter
  run: go test ./...
```

- Always preserve the existing compiler/interpreter separation and tests.
- Ask first before adding dependencies, changing the Go module path or modifying CLI behavior.
- Never commit credentials, generated binaries or archives; never publish a release or push a tag as part of local implementation without authorization.
- Do not add MSI installers, package-manager integrations or machine-wide configuration changes. User-local command-line installers are explicitly approved for this Alpha.

## Acceptance and verification

- Existing Go tests, vet and build pass locally, and the built CLI passes the example smoke test.
- Workflow configuration passes a GitHub Actions-aware validator where available.
- All six target executables can be cross-compiled; archive names, contents and checksums match the contract.
- CI runs automatically on GitHub after these files are pushed. A test version tag exercises the release flow after maintainer approval; local validation alone is not proof of a successful hosted release.
- Installation documentation covers all three operating systems and source installation.
- Maintainers configure required CI status checks in GitHub branch protection; workflow files alone cannot enforce merge restrictions.

## Open questions

None. The platforms and tag-based publishing model have been approved.
