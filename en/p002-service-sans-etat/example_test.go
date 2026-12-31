package stateless_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	stateless "github.com/hbenslama/the-scaling-edge/en/p002-service-sans-etat"
)

func Example() {
	key := []byte("read-from-the-secrets-manager") // P086
	codec := stateless.Codec{Key: key, Now: time.Now}
	handler := func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}
		s, err := codec.Decode(ck.Value) // no local memory consulted
		if err != nil {
			http.Error(w, "session must be renewed", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "cart %s", s.CartID)
	}

	v, _ := codec.Encode(stateless.Session{UserID: "u-42", CartID: "c-7",
		Expiry: time.Now().Add(30 * time.Minute).Unix()})
	for i := 0; i < 3; i++ { // three requests, three different instances
		req := httptest.NewRequest("GET", "/cart", nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: v})
		rec := httptest.NewRecorder()
		http.HandlerFunc(handler).ServeHTTP(rec, req)
		fmt.Println(rec.Code, rec.Body.String())
	}
	// Output:
	// 200 cart c-7
	// 200 cart c-7
	// 200 cart c-7
}
