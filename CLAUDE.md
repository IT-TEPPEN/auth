# CLAUDE.md

## Code and documents
1. Types first: argument and return types should tell what a method does. A method with side effects returns only `error` where the layer allows it.
2. Then the name. Types that do not fit the name show a design problem: fix the design.
3. Steps 1–2 must make each method's responsibility clear. Comment only what they cannot express; comments drift from the code and mislead readers, AI included. Comments are in English.
4. Do not justify code by the Python version.
5. Documents (`docs/`, `adr/`, README) hold only what code cannot: communication with the outside, the context split, and each context's responsibility. Delete what the code already shows. Enforce dependency direction with tests (archtest) rather than documents.

## Backend structure
Follow ADR-007 (`adr/007-backend-package-structure.md`). `go test ./...` runs `internal/archtest`, which enforces it.
