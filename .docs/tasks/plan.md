# Implementation plan: CI/CD and distribution

Implement the approved [specification](../spec/ci-cd-spec.md) without changing the language, CLI or Go module path. Tasks are tracked in [todo.md](todo.md).

## Order and decisions

1. Add reusable CI: formatting, vet, tests, native build and exact-output smoke checks on stable Go across three operating systems, plus Go 1.22 on Linux. Upload native binaries as short-lived artifacts.
2. Add tag-based releases depending on that CI: validate the tag, cross-compile six targets with Go, archive the binaries, require the complete asset set, generate checksums and publish a draft only after all assets are uploaded.
3. Document downloading, checksum verification, PATH installation, source installation, upgrades, uninstallation and maintainer release procedures. Link these from the README and getting-started guide.
4. Validate the workflows with actionlint, run existing Go checks and smoke tests, and exercise cross-compilation, archive contents and failure paths locally. Record hosted-only checks separately.

CI precedes releases; release asset names precede installation examples. No parallel agents or new application dependencies are needed.

## Risks and mitigations

- Workflow files cannot enable branch protection: document the required repository setting.
- Cross-compilation does not prove execution on every CPU: run native smoke tests on hosted operating systems and state the limit of local verification.
- Partial uploads must not create public releases: explicitly create a draft and publish only after verifying the full asset set.
- Workflow supply-chain changes: pin official Actions to verified release commit hashes and use least-privilege tokens.
- Keep Go 1.22 as a compatibility check, not the release toolchain; build distributions with stable Go.
- Do not push commits, tags, change repository settings or publish releases during local implementation.

## Checkpoints

- After CI: existing tests, vet, build and the example smoke test pass locally.
- After releases: workflow validation and six-target build/package validation pass.
- At completion: docs agree with asset names and commands; any GitHub-hosted verification still pending is explicit.

## Approved installer extension

Add offline Go integration tests first, then user-local Shell and PowerShell installers. Add the scripts to release assets/checksums and update installation instructions. Require explicit version selection, fixed HTTPS download locations, fail-closed archive/checksum validation and idempotent user PATH setup. Tests isolate HOME/LOCALAPPDATA and never write the developer's persistent Windows PATH. After local checks and hosted CI pass, continue the authorized `v0.1.0-alpha.1` release and verify actual downloads. MSI and package-manager integrations remain out of scope.
