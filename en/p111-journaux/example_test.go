package logs_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/hbenslama/the-scaling-edge/en/p111-journaux"
)

func Example() {
	base := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{} // time removed for the example
			}
			return a
		}})
	log := slog.New(logs.Handler{Handler: base}).
		With("service", "payment")

	pay := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.InfoContext(r.Context(), "payment accepted",
			"order", "C-1042", "amount_cents", 4200)
	})
	h := logs.Middleware(pay, func() string { return "r-7f3a" })
	req := httptest.NewRequest("POST", "/payments", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	// Output:
	// {"level":"INFO","msg":"payment accepted","service":"payment","order":"C-1042","amount_cents":4200,"request_id":"r-7f3a"}
}
