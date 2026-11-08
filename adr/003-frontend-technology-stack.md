# ADR-003: Frontend Technology Stack

## Status
Accepted

## Context
Our OIDC authentication application requires a modern, maintainable frontend that can integrate seamlessly with our Go backend API. We need to select appropriate technologies for user interface development, styling, and build tooling.

## Decision
We will use the following frontend technology stack:

### UI Framework
- **React 19** - Component-based UI library, with React Router 7 (SPA served by the Go server)
  - Rationale: Mature ecosystem, excellent TypeScript support, large community
  - Alternative considered: Vue.js (rejected due to smaller enterprise adoption)

### Type Safety
- **TypeScript 5.0+** - Static type checking
  - Rationale: Prevents runtime errors, improves developer experience, better IDE support
  - Alternative considered: Plain JavaScript (rejected due to lack of type safety)

### Styling
- **Tailwind CSS 4** - Utility-first CSS framework
  - Rationale: Rapid development, consistent design system, smaller bundle size
  - Alternative considered: Styled Components (rejected due to runtime overhead)

### Build Tool
- **Vite 7** - Fast build tool and development server
  - Rationale: Fast HMR, optimized builds, excellent TypeScript support
  - Alternative considered: Create React App (rejected due to slower build times)

## Consequences

### Positive
- Fast development iteration with hot module replacement
- Type safety reduces runtime errors
- Consistent UI styling with utility classes
- Modern build tooling with optimized production builds

### Negative
- Learning curve for developers unfamiliar with Tailwind CSS
- Larger initial bundle size compared to minimal CSS frameworks

## Compliance
This decision follows ADR-002 Technology Selection Policy:
- All selected technologies are stable versions
- Using latest patch versions as of selection date
- Focus on long-term maintainability and community support