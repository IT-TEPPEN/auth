// Package usecase holds the system user use cases, one type per use case (ADR-007). It may import
// only domain, port, platform/secret, platform/audit, platform/principal and platform/derrors.
//
// Only an admin or a manager of the system user may change it or its keys (ADR-013, mayChange).
// Anyone signed in may read them (as in the Python version), but key values are never returned
// after they are issued.
package usecase
