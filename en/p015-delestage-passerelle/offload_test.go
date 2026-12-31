package offload

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var svc = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ip=", r.Header.Get("X-Forwarded-For"), " ",
		strings.Repeat("a", 100))
})

func call(h http.Handler, remote, xff string, gz bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = remote
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	if gz {
		req.Header.Set("Accept-Encoding", "gzip, br")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestChain(t *testing.T) {
	h := Chain(svc, AllowCIDR("10.0.0.0/8"), Forwarded, Gzip)
	if c := call(h, "203.0.113.9:5000", "10.0.0.1", false).Code; c != 403 {
		t.Fatalf("spoofing through X-Forwarded-For accepted: %d", c)
	}
	rec := call(h, "10.1.2.3:5000", "1.1.1.1", true)
	if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	if !strings.HasPrefix(string(body), "ip=10.1.2.3 ") {
		t.Fatalf("body %q", body)
	}
}

func TestNoGzipWhenNotAccepted(t *testing.T) {
	rec := call(Chain(svc, Gzip), "10.0.0.1:1", "", false)
	if rec.Header().Get("Content-Encoding") != "" || !strings.HasPrefix(rec.Body.String(), "ip=") {
		t.Fatal("compression that was not requested")
	}
}
