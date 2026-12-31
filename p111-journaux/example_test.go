package journaux_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/hbenslama/the-scaling-edge/p111-journaux"
)

func Example() {
	base := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{} // heure retirée pour l'exemple
			}
			return a
		}})
	log := slog.New(journaux.Handler{Handler: base}).
		With("service", "paiement")

	pay := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.InfoContext(r.Context(), "paiement accepté",
			"commande", "C-1042", "montant_centimes", 4200)
	})
	h := journaux.Middleware(pay, func() string { return "r-7f3a" })
	req := httptest.NewRequest("POST", "/paiements", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	// Output:
	// {"level":"INFO","msg":"paiement accepté","service":"paiement","commande":"C-1042","montant_centimes":4200,"request_id":"r-7f3a"}
}
