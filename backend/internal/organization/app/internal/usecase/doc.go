// Package usecase holds the organization use cases, one type per use case (ADR-007). It may import
// only domain, port, platform/audit, platform/derrors and platform/principal.
// The hierarchy is small and rarely changed, so each use case loads it whole (ADR-009).
package usecase
