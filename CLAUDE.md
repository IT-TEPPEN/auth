# CLAUDE.md

## Code comments
- Write code comments in English (Go, SQL, scripts, Dockerfiles, CI and config files). Docs (`docs/`, `adr/`, README) may stay in Japanese.
- Write a comment only when it adds what the code cannot show: the reason, Python-version compatibility, rules to follow, units or formats.
- Do not restate names, types or signatures (e.g. "Save implements Repository", "NewX creates X", getter descriptions).

Details: `.github/instructions/code-comments.md` and ADR-006.

## Backend structure
Follow ADR-007 (`adr/007-backend-package-structure.md`). `go test ./...` runs `internal/archtest`, which enforces it.
