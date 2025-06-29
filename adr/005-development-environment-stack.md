# ADR-005: Development Environment Stack

## Status
Accepted

## Context
Our development team needs a consistent, reproducible development environment that supports both backend Go development and frontend React development. We need to select appropriate containerization, database management, and development tools.

## Decision
We will use the following development environment stack:

### Containerization
- **Docker & Docker Compose** - Container platform and orchestration
  - Rationale: Consistent environment across platforms, easy service management, wide adoption
  - Alternative considered: Podman (rejected due to less widespread tooling support)

### Development Environment
- **VS Code DevContainer** - Containerized development environment
  - Rationale: Consistent setup across team, pre-configured extensions, isolated dependencies
  - Alternative considered: Local development (rejected due to environment consistency issues)

### Database Management
- **pgAdmin** - PostgreSQL administration tool
  - Rationale: Web-based interface, comprehensive features, excellent PostgreSQL support
  - Alternative considered: DBeaver (rejected due to Java dependency in container)

### Development Tools
- **Air** - Go hot reload tool
  - Rationale: Fast development iteration, automatic rebuild on file changes
  - Alternative considered: Manual restarts (rejected due to slow development cycle)

- **Vite** - Frontend development server
  - Rationale: Fast HMR, optimized for modern frontend development
  - Alternative considered: Webpack Dev Server (rejected due to slower performance)

## Consequences

### Positive
- Consistent development environment across all team members
- Easy onboarding for new developers
- Isolated dependencies prevent conflicts
- Fast development iteration with hot reload

### Negative
- Requires Docker knowledge for troubleshooting
- Higher resource usage compared to native development
- Potential networking complexity in containerized environment

## Compliance
This decision follows ADR-002 Technology Selection Policy:
- All selected technologies are stable versions
- Using latest patch versions as of selection date
- Focus on developer productivity and environment consistency