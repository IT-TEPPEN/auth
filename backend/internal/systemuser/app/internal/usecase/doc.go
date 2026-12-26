// Package usecase holds the system user use cases, one type per use case (ADR-007). It may import
// only domain, port, platform/audit, platform/principal and platform/derrors.
//
// Only an owner of an approved app creates its system users (ADR-026 §8); only an admin or a manager
// of a system user changes it (ADR-013, changerOf). Anyone signed in reads them.
package usecase
