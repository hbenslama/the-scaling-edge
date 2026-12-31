package stateless_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	stateless "github.com/hbenslama/the-scaling-edge/p002-service-sans-etat"
)

func Example() {
	key := []byte("lue-dans-le-gestionnaire-de-secrets") // P086
	codec := stateless.Codec{Key: key, Now: time.Now}
	handler := func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "connexion requise", http.StatusUnauthorized)
			return
		}
		s, err := codec.Decode(ck.Value) // aucune mémoire locale consultée
		if err != nil {
			http.Error(w, "session à renouveler", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "panier %s", s.CartID)
	}

	v, _ := codec.Encode(stateless.Session{UserID: "u-42", CartID: "c-7",
		Expiry: time.Now().Add(30 * time.Minute).Unix()})
	for i := 0; i < 3; i++ { // trois requêtes, trois instances différentes
		req := httptest.NewRequest("GET", "/panier", nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: v})
		rec := httptest.NewRecorder()
		http.HandlerFunc(handler).ServeHTTP(rec, req)
		fmt.Println(rec.Code, rec.Body.String())
	}
	// Output:
	// 200 panier c-7
	// 200 panier c-7
	// 200 panier c-7
}
