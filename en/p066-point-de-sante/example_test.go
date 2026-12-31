package health_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p066-point-de-sante"
)

func Example() {
	dbDown := func(context.Context) error { return errors.New("empty pool") }
	cacheOK := func(context.Context) error { return nil }
	c := &health.Checker{
		Timeout: 200 * time.Millisecond,
		Checks:  map[string]health.Check{"database": dbDown, "redis": cacheOK},
	}
	mux := http.NewServeMux()
	c.Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for _, p := range []string{"/healthz", "/readyz"} {
		res, _ := http.Get(srv.URL + p)
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		line := fmt.Sprintf("%s %d %s", p, res.StatusCode, body)
		fmt.Println(strings.TrimSpace(line))
	}
	// Output:
	// /healthz 200
	// /readyz 503 {"database":"failed","redis":"ok"}
}
