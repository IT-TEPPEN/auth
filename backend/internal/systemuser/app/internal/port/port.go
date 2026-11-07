// Package port defines the ports of the system user use cases (implemented in platform/database).
package port

import "context"

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
