# Development Scope Management Guidelines

## Principle
When working on issues, focus strictly on the specific scope outlined in the issue description. Avoid implementing broader functionality that is not explicitly required.

## Guidelines

### 1. Issue Scope Adherence
- Address only the specific requirements mentioned in the issue
- Avoid adding features, logic, or implementations beyond the issue scope
- If broader changes seem necessary, discuss with the team first

### 2. DevContainer Setup Issues
For DevContainer and environment setup issues:
- Focus on infrastructure and development environment setup
- Keep application logic minimal (Hello World level)
- Prioritize getting the development environment working over feature implementation
- Database schemas and complex business logic should be handled in separate issues

### 3. Code Minimalism
- Write the minimum code necessary to achieve the issue requirements
- Avoid over-engineering or premature optimization
- Keep dependencies minimal unless specifically required
- Remove unused code, files, and dependencies

### 4. Documentation Scope
- Only update documentation directly related to the changes being made
- Avoid comprehensive documentation rewrites unless that's the issue focus
- Reference existing ADRs and guides rather than duplicating content

### 5. Testing Scope
- Only add tests specifically required by the issue
- Don't implement comprehensive test suites unless that's the issue focus
- Ensure existing tests continue to pass

## When to Escalate
If you identify issues beyond the current scope:
- Create separate issues for broader improvements
- Document technical debt for future consideration
- Discuss architectural changes with the team before implementation

## Examples

### ✅ Good Scope Adherence
- Issue: "Setup DevContainer" → Focus on Docker, VS Code config, basic app structure
- Issue: "Add user authentication" → Focus only on auth endpoints and user model
- Issue: "Fix build errors" → Focus only on making the build pass

### ❌ Scope Creep
- Issue: "Setup DevContainer" → Implementing full OIDC flows, complex database schemas
- Issue: "Add user authentication" → Building complete admin panel and user management
- Issue: "Fix build errors" → Refactoring entire application architecture

## Enforcement
All pull requests will be reviewed for scope adherence. Changes that extend beyond the issue scope may be requested to be split into separate pull requests.