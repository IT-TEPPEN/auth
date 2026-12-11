# ADR-004: Backend Technology Stack

## Status
Accepted

## Context
Our OIDC authentication application requires a secure, high-performance backend that can handle authentication flows, JWT token management, and API endpoints. We need to select appropriate technologies for the server framework, database, and supporting libraries.

## Decision
We will use the following backend technology stack:

### Programming Language
- **Go** (version pinned in `backend/go.mod`) - Systems programming language
  - Rationale: Excellent performance, built-in concurrency, strong security features, static compilation
  - Alternative considered: Node.js (rejected due to runtime vulnerabilities and performance concerns)

### Web Framework
- **Gin** - HTTP web framework for Go
  - Rationale: Lightweight, fast, excellent middleware support, JSON binding
  - Alternative considered: Echo (rejected due to smaller community), Standard library (rejected due to lack of conveniences)

### Database
- **PostgreSQL 16+** - Relational database
  - Rationale: ACID compliance, JSON support, excellent performance, strong security features
  - Alternative considered: MySQL (rejected due to less advanced JSON features)

### Authentication
- **JWT (JSON Web Tokens)** - Token-based authentication
  - Rationale: Stateless, secure, industry standard for OIDC
  - Alternative considered: Session-based auth (rejected due to scalability concerns)

### Documentation
- **Swagger/OpenAPI** - API documentation
  - Rationale: Industry standard, interactive documentation, code generation support
  - Alternative considered: Manual documentation (rejected due to maintenance overhead)
  - Superseded for `/api/v3`: its OpenAPI is written by hand and checked against the routes by tests (ADR-018 section 6)

## Consequences

### Positive
- High performance and low resource usage
- Strong type safety and compile-time error checking
- Excellent security features built into the language
- Easy deployment with static binaries
- Robust database with strong consistency guarantees

### Negative
- Steeper learning curve for developers unfamiliar with Go
- Less extensive ecosystem compared to Node.js or Python

## Compliance
This decision follows ADR-002 Technology Selection Policy:
- All selected technologies are stable versions
- Using latest patch versions as of selection date
- Focus on security and performance for authentication use cases