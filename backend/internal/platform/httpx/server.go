package httpx

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Timeouts for the HTTP server. WriteTimeout must cover the slowest request:
// password hashing plus sending an email (the SMTP deadline is 30 seconds).
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 120 * time.Second
	// shutdownTimeout is how long in-flight requests may finish after a stop signal.
	shutdownTimeout = 20 * time.Second
)

// Serve serves h on ln until ctx is cancelled, then stops accepting connections and
// waits up to shutdownTimeout for in-flight requests. Request contexts are not derived
// from ctx, so a stop signal does not cancel requests that are already running.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
