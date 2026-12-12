# Code Comment Guidelines

## Principle
If the code can say it, write no comment. Write code comments in English, and only on logic whose intent the code cannot show.

## Guidelines

### 1. Language
- All code comments are in English: Go, SQL, scripts, Dockerfiles, CI and other config files
- Documentation (`docs/`, `adr/`, README) may stay in Japanese
- Error messages and test failure messages are strings, not comments, and are out of scope

### 2. Say it in code first
- Use names, types, function boundaries and tests to say what the code does and why
- When a comment would be needed to understand the code, change the code instead
  - e.g. a repository method that locks the row is `FindForUpdate`, not `Find` with a comment that it locks
  - e.g. a rule a concurrent change must keep is a test, not a comment
- No comment is required anywhere: not on transactions, exported names (the golint rule is not adopted) or use cases

### 3. When to comment
- Only logic whose intent stays unclear after the code says what it can:
  - behavior kept for compatibility with the Python version
  - a workaround for an outside system (a library, a database, a browser)
  - a contract the type cannot express (e.g. returns nil when not found)
- Do not restate what names, types or signatures already say
  - e.g. `// Save implements Repository`, `// NewX creates X`, comments on getters

See ADR-006 (コーディング規約 / コメント).
