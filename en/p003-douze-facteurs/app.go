// Package twelve implements the P003 Twelve-Factor App pattern from the
// book The Scaling Edge: two of the twelve factors, configuration through
// the environment (III) and graceful shutdown (IX).
// Tested companion code: go test -race ./...
package twelve

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"
)

// Config is everything that changes between deployments, and nothing else.
type Config struct {
	Port        int
	DatabaseURL string
	Shutdown    time.Duration
}

// Load reads the configuration from the environment and reports every
// error at once, so that a failed start is fixed in one go.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	c := Config{Port: 8080, Shutdown: 20 * time.Second} // ① safe defaults
	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("invalid PORT: %q", v))
		}
		c.Port = p
	}
	if c.DatabaseURL = getenv("DATABASE_URL"); c.DatabaseURL == "" {
		errs = append(errs, errors.New("missing DATABASE_URL")) // ②
	}
	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %q", v))
		}
		c.Shutdown = d
	}
	return c, errors.Join(errs...)
}

// Serve serves until ctx is canceled (SIGTERM signal), then finishes the
// requests in flight within the grace period before returning.
func Serve(
	ctx context.Context, l net.Listener, h http.Handler, grace time.Duration,
) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done(): // ③ the orchestrator asks to stop
	}
	sctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil { // ④ drain
		return fmt.Errorf("incomplete shutdown: %w", err)
	}
	return nil
}
