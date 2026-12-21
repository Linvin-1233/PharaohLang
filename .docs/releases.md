# CI and releases

## Continuous integration

[`.github/workflows/ci.yml`](../.github/workflows/ci.yml) runs on all branch pushes and pull requests. The release workflow also calls it for the tagged commit before building release archives.

Each matrix job checks formatting, runs `go vet ./...` and `go test ./...`, builds the standalone CLI and smoke-tests compilation and interpretation against the basic shared example. The output comparison is byte-for-byte, including the absence of a trailing newline. A formatting failure reports files to fix rather than rewriting them.

The repository's `.gitattributes` pins Go source files and installer scripts to LF even when Windows Git enables `core.autocrlf`. This prevents checkout-only line-ending changes from failing `gofmt` or POSIX scripts; the same formatting gate remains enforced on every OS. Offline installer integration tests run through `go test ./...`, using temporary homes and fixture downloads. Windows tests substitute the user-environment persistence boundary rather than changing the developer's registry.

The matrix uses stable Go on `ubuntu-latest`, `windows-latest` and `macos-latest`, plus Go `1.22.x` on Linux. `GOTOOLCHAIN=local` prevents automatic toolchain upgrades from hiding minimum-version incompatibility. Both CI binaries and release binaries use `CGO_ENABLED=0`.

Stable jobs upload native executable artifacts for seven days. The artifact name identifies the runner's actual OS/CPU and source commit; hosted runner architectures may change over time. Release archives cover all six supported targets regardless of native runner architecture. Cross-compilation alone is not a runtime test on every target CPU.

In **Settings > Branches** or a branch ruleset, enable required status checks and require **CI passed** after the first successful CI run. That aggregate job fails if any matrix job fails or is cancelled. Workflow files alone do not enable branch protection.

## Publish a version

1. Merge the intended changes, confirm CI is green and choose the version. Use a major version for breaking changes, a minor version for backward-compatible features and a patch version for fixes. Summarize user-facing changes in the release notes.
2. Ensure these workflow files are included in the commit being tagged and GitHub Actions is enabled for the repository.
3. From that commit, create and push an annotated tag. These commands trigger a public release after verification succeeds:

   ```sh
   git tag -a v0.1.0 -m "Release v0.1.0"
   git push origin v0.1.0
   ```

   Replace the example with the intended version. Use a suffix such as `v0.1.0-rc.1` for a prerelease. The workflow accepts `vMAJOR.MINOR.PATCH` with an optional dot-separated alphanumeric/hyphen prerelease suffix; build-metadata suffixes (`+...`) are not supported.

4. Watch the [Release workflow](https://github.com/Linvin-1233/PharaohLang/actions/workflows/release.yml). It validates the tag, runs the reusable CI, cross-compiles with stable Go, then collects the six archives.
5. Confirm the release contains these files, substituting the actual tag:

   ```text
   maat_v0.1.0_linux_amd64.tar.gz
   maat_v0.1.0_linux_arm64.tar.gz
   maat_v0.1.0_darwin_amd64.tar.gz
   maat_v0.1.0_darwin_arm64.tar.gz
   maat_v0.1.0_windows_amd64.zip
   maat_v0.1.0_windows_arm64.zip
   install.sh
   install.ps1
   checksums.txt
   ```

The version comes from the tag, not a second version constant. Each archive contains only `maat` or `maat.exe` at its root; Unix archives explicitly store executable permissions. The linux/amd64 build also uploads the two installer scripts. The publisher verifies the exact six-archive/two-script set and archive entries, computes binary-mode SHA-256 checksums (`hash *filename`) for all eight assets, creates a draft, uploads all nine files and only then publishes it. Prerelease tags are marked as prereleases and are not marked Latest. Stable releases use GitHub's automatic Latest selection.

GitHub generates initial release notes; review and edit them to describe user-facing changes. Workflows use the built-in `GITHUB_TOKEN`, with `contents: write` restricted to the publishing job. No personal access token or custom secret is needed. Organization policies must allow the publishing job's requested permission. Official Actions are pinned to release commit hashes; update those hashes alongside their version comments when maintaining the workflows.

## Failures and recovery

- Formatting, vet, tests, smoke checks or build failures block publication. Fix the issue; never skip tests or weaken checks to publish.
- A missing archive or unexpected archive content blocks publication. Inspect all build jobs, not just the first failing target.
- An upload/publishing failure can leave an unpublished draft. Inspect it, delete only that failed draft through GitHub (keep the tag), then rerun the workflow. The workflow deliberately does not overwrite existing releases or silently replace assets.
- Never move a published tag. For a released defect, publish a corrected version. Users can reinstall the previous version while a fix is prepared; see [installation](installation.md).
- Do not delete public releases or artifacts just to rerun a workflow. Recover a published release through a new version instead.

## Verification

Local verification should include:

```sh
gofmt -l cmd internal scripts
go vet ./...
go test ./...
go build -trimpath -o dist/ ./cmd/maat
actionlint .github/workflows/ci.yml .github/workflows/release.yml
```

Also run the basic CLI example, cross-compile each OS/CPU pair, inspect archives, verify checksums and test invalid tags and incomplete assets. Use temporary installation directories; do not change the developer's PATH during verification.

Implementation validation on Windows/amd64:

- Go 1.27.0: existing tests, vet, formatting, native build and exact-output CLI smoke checks passed.
- Go 1.22.12: the existing test suite passed with the minimum supported toolchain.
- actionlint 1.7.12: both workflows passed validation. This is separate developer tooling, not a module dependency.
- Commands extracted from the workflows built all six targets; embedded build information confirmed OS, CPU, disabled CGO and `-trimpath`. Archive entries matched the built binaries, Unix archive permissions were `0755`, and manifest digests matched independent SHA-256 calculations.
- Invalid tags, unformatted Go code, failed/cancelled/skipped CI results, missing/extra archives, wrong archive entries and corrupt ZIP/gzip data were rejected. A tag-validation condition mutation was detected. The corrupt-gzip check specifically guards against hiding a failed `tar` command inside a successful `test` command substitution.
- Publishing commands were checked with a local `gh` stub: drafts precede publication, prerelease flags are set, and upload failure prevents publication. No real release was created.
- Source installation into an isolated `GOBIN` worked. The PowerShell checksum/extraction instructions worked against a generated archive and rejected a wrong checksum, without changing persistent PATH settings.
- The first hosted Windows run exposed automatic CRLF checkout conversion. A fresh clone with `core.autocrlf=true` reproduced 21 formatting failures; the LF attribute fixes the checkout while still rejecting an intentionally unformatted Go fixture.

Initial local limits: builds were cross-compiled on Windows, not executed on all target CPUs. Git Bash lacked Info-ZIP's `zip`, so the local packaging check used a Python standard-library ZIP adapter. Real Ubuntu packaging and GitHub publishing were subsequently exercised by the Alpha release below.

## Verified Alpha publication

[`v0.1.0-alpha.1`](https://github.com/Linvin-1233/PharaohLang/releases/tag/v0.1.0-alpha.1) was published on 2026-12-21 from commit `c033a40e04cc61e3379315c338c5775b10e44852`, as a prerelease and not Latest.

- [Hosted CI](https://github.com/Linvin-1233/PharaohLang/actions/runs/50826881904) passed on Windows, Linux and macOS with stable Go, plus Go 1.22 on Linux. This includes the offline platform-specific installer tests.
- The [tagged release workflow](https://github.com/Linvin-1233/PharaohLang/actions/runs/50828062493) passed reusable CI, all six builds, real Ubuntu ZIP/tar packaging and complete draft-to-public publishing.
- All nine public assets were downloaded. The eight manifest digests matched independent calculations; installer bytes matched tagged source; archive entries and Unix `0755` modes were correct. ELF, Mach-O and PE headers matched the advertised CPUs, and embedded Go metadata identified the tagged clean commit with disabled CGO and `-trimpath`.
- The downloaded Windows/amd64 CLI passed compilation checking and exact-output interpretation of the basic shared example.
- The published PowerShell installer was executed under the existing RemoteSigned policy, without changing execution policy. It downloaded and verified the real release, installed and reinstalled into a temporary LOCALAPPDATA with `-NoPath`, and the installed CLI passed the same smoke checks. Persistent user PATH was unchanged.

Branch protection remains a manual repository setting. Runtime testing of every released OS/CPU combination is still outstanding; hosted native CI and cross-compilation are not equivalent to executing all six downloaded binaries. For user installation commands, see [installation](installation.md).
