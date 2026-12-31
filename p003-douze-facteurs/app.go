// Package twelve implémente deux facteurs du pattern P003 Application douze
// facteurs du livre The Scaling Edge : la configuration par l'environnement
// (III) et l'arrêt propre (IX). Code compagnon testé : go test -race ./...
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

// Config est tout ce qui change d'un déploiement à l'autre, et rien d'autre.
type Config struct {
	Port        int
	DatabaseURL string
	Shutdown    time.Duration
}

// Load lit la configuration dans l'environnement et signale toutes les
// erreurs d'un coup, pour qu'un démarrage raté se corrige en une fois.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	c := Config{Port: 8080, Shutdown: 20 * time.Second} // ① défauts sûrs
	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("PORT invalide : %q", v))
		}
		c.Port = p
	}
	if c.DatabaseURL = getenv("DATABASE_URL"); c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL manquante")) // ②
	}
	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT : %q", v))
		}
		c.Shutdown = d
	}
	return c, errors.Join(errs...)
}

// Serve sert jusqu'à l'annulation de ctx (signal SIGTERM), puis termine les
// requêtes en cours dans le délai imparti avant de rendre la main.
func Serve(
	ctx context.Context, l net.Listener, h http.Handler, grace time.Duration,
) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done(): // ③ l'orchestrateur demande l'arrêt
	}
	sctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil { // ④ on draine
		return fmt.Errorf("arrêt incomplet : %w", err)
	}
	return nil
}
