// Package app holds the system user use cases and the ports they need.
//
// Only an owner of an approved app creates its system users (ADR-026 §8); only an admin or a manager
// of a system user changes it (ADR-013, changerOf). Anyone signed in reads them.
package app
