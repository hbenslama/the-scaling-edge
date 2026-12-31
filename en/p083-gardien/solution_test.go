package gatekeeper

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Solution to the exercise of entry P083. Statement and explanation:
// solutions/, at the root of the repository.

// OrderBody : the body's schema, written in Go. A JSON Schema file says the same thing.
type OrderBody struct {
	Event string `json:"event"`
	Seats int    `json:"seats"`
}

// Validate refuses an unknown field, a wrong type, an out-of-range value.
func Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body) // bounded by MaxBytesReader in Gate
		if err != nil {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
			return
		}
		var b OrderBody
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&b) != nil || dec.More() || b.Event == "" || b.Seats < 1 || b.Seats > 10 {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw)) // the service reads the same body
		next.ServeHTTP(w, r)
	})
}

func TestBodySchema(t *testing.T) {
	h := Gate(Rules{MaxBody: 200, Allowed: map[string][]string{"/orders": {"POST"}}},
		Validate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.Copy(w, r.Body) })))
	for body, want := range map[string]int{
		`{"event":"e42","seats":2}`:                    200,
		`{"event":"e42","seats":2,"price":1}`:          400, // unknown field
		`{"event":"e42","seats":"2"}`:                  400,
		`{"event":"e42","seats":0}`:                    400,
		`{"seats":2}`:                                  400,
		`{"event":"e42","seats":2}{"seats":9}`:         400, // two documents
		`{"event":"` + strings.Repeat("x", 300) + `"}`: 413,
	} {
		r := httptest.NewRequest("POST", "/orders", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer x")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != want || want == 200 && rec.Body.String() != body {
			t.Errorf("%.40s: %d %s", body, rec.Code, rec.Body)
		}
	}
}
