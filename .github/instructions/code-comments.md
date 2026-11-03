# Code Comment Guidelines

## Principle
Write code comments in English, and only when they add information the code cannot show.

## Guidelines

### 1. Language
- All code comments are in English: Go, SQL, scripts, Dockerfiles, CI and other config files
- Documentation (`docs/`, `adr/`, README) may stay in Japanese
- Error messages and test failure messages are strings, not comments, and are out of scope

### 2. Only necessary comments
- Do not restate what names, types or signatures already say
  - e.g. `// Save implements Repository`, `// NewX creates X`, comments on getters
- Do write what the code cannot show:
  - why the code does something
  - behavior kept for compatibility with the Python version
  - rules to follow (e.g. where `Restore...` may be called)
  - units, formats and other non-obvious facts
- Every exported name does not need a doc comment (the golint rule is not adopted)

See ADR-006 (コーディング規約 / コメント).
