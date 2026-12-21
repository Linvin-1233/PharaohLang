# Ma'at (PharaohLang) — Agent Guide

Ma'at is implemented in Go and uses only the standard library.

## Commands

| Action | Command |
|--------|---------|
| Build | `go build -o dist/ ./cmd/maat` |
| Test | `go test ./...` |
| Vet | `go vet ./...` |
| Run benchmarks | `go test ./internal/maat -run '^$' -bench . -benchmem` |

Format Go code with `gofmt`. The CLI is in `cmd/maat` and language stages are in `internal/maat`.
Keep the README concise. Write detailed documentation in English under `.docs/` without emoji.
The programs in `examples/` are shared by the documentation, tests and benchmarks. Other `.maat` files are ignored.

## Language conventions

- Source files use `.maat` extension.
- Ma'at programs should prefer sacred-script identifiers (e.g. `𓂀𓃀𓏏`). Latin identifiers are acceptable for documentation, interop, or tests.
- Compiler internals must **never** use sacred-script identifiers except in test fixtures.

## Compiler architecture

Keep these stages strictly separated, with no mixing:

```
Source → Lexer → Parser → AST → Interpreter/Backend
```

- No lexing logic inside the parser.
- No parsing logic inside execution.
- No compiler internals inside CLI handling.

## File naming

Use conventional names for project files such as `README.md`, `go.mod` and `AGENTS.md`. Ma'at `.maat` source files should follow Ma'at naming conventions.

## Priorities

1. Correctness — 2. Simplicity — 3. Consistency — 4. Maintainability

Don't add features only because they look unusual.
