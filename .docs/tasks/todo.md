# CI/CD implementation tasks

## 1. Reusable CI

- [x] Add `.github/workflows/ci.yml` for branch pushes, PRs and workflow reuse.
- [x] Gate native builds on formatting, vet, tests and exact-output smoke checks; upload unique artifacts.
- Verify: run Go checks and CLI smoke tests locally; validate workflow syntax in task 4.
- Dependencies: none. Scope: one workflow.

## 2. Versioned downloads

- [x] Add `.github/workflows/release.yml`, requiring task 1 for the tagged commit.
- [x] Build/archive six targets, verify the expected assets and checksums, and publish through a draft with write access only in the publishing job.
- Verify: actionlint plus local execution of build/package commands and negative checks for invalid tags and incomplete assets.
- Dependencies: task 1. Scope: one workflow.

## 3. Installation and maintenance documentation

- [x] Add `.docs/installation.md` and `.docs/releases.md`; update README and getting-started links.
- [x] Cover all platforms, source installation, upgrades, removal and branch protection.
- Verify: check links and commands against the implementation; test installation in a temporary directory, not the user's PATH.
- Dependencies: task 2 asset naming. Scope: four documentation files.

## 4. Final verification

- [x] Validate workflows, six target binaries, archive contents, checksums and negative paths.
- [x] Review the diff for scope, permissions and correctness; record results in `.docs/releases.md`.
- [x] Explicitly separate local validation from the first hosted CI/release run, which requires a maintainer push.
- Dependencies: tasks 1–3. Scope: verification and task status only.

## Release follow-up

- [x] Commit and push the changes; verify hosted CI.
- [ ] Require **CI passed** in branch protection (repository setting, not changed automatically).
- [x] Publish `v0.1.0-alpha.1`, verify all public downloads and test Windows/amd64 installation and execution.
- [ ] Runtime-test the other released OS/CPU combinations beyond hosted native CI coverage.

## 5. Approved command-line installers

- [x] Add offline Go integration tests for successful install/reinstall, PATH idempotency, invalid input, bad checksums, unexpected archive entries and download failures.
- [x] Implement user-local `scripts/install.sh` and `scripts/install.ps1`, with automatic OS/CPU selection and opt-out PATH updates.
- [x] Include both scripts in release assets/checksums and update the installation/changelog documentation.
- [x] Verify locally and on hosted CI; resume the authorized Alpha publication only after checks pass.
- Verify: `go test ./scripts`, `go test ./...`, `go vet ./...`, actionlint, then an actual Alpha release download/install check in temporary directories.
- Dependencies: tasks 1–4. Scope: installer scripts, tests, release packaging and documentation only.
