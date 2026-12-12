# CLAUDE.md

## Code comments
- Write code comments in English (Go, SQL, scripts, Dockerfiles, CI and config files). Docs (`docs/`, `adr/`, README) may stay in Japanese.
- Say it in code first: names, types, function boundaries and tests. If the code can say it, write no comment.
- Comment only logic whose intent the code cannot show (e.g. Python-version compatibility, a workaround for an outside system).
- When code needs a comment to be understood, fix the code instead (e.g. `FindForUpdate`, not `Find` with a comment that it locks).
- No comment is required anywhere: not on transactions, exported names or use cases.

Details: `.github/instructions/code-comments.md` and ADR-006.

## Backend structure
Follow ADR-007 (`adr/007-backend-package-structure.md`). `go test ./...` runs `internal/archtest`, which enforces it.
