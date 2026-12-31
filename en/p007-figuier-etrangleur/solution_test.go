package strangler

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// Solution to the exercise of entry P007. Statement and explanation:
// solutions/, at the root of the repository.

// Shadow serves the old system and compares the new one's response in the background.
type Shadow struct {
	Old, New http.Handler
	Timeout  time.Duration
	Diff     func(path string, oldCode, newCode int)
	wg       sync.WaitGroup
}

func (s *Shadow) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	old := httptest.NewRecorder()
	s.Old.ServeHTTP(old, r)
	maps.Copy(w.Header(), old.Header())
	w.WriteHeader(old.Code)
	w.Write(old.Body.Bytes()) // ① the client only sees the old one
	if r.Method != http.MethodGet {
		return // ② never a double write
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), s.Timeout)
		defer cancel() // ③ the new system's timeout does not depend on the client
		rec := httptest.NewRecorder()
		s.New.ServeHTTP(rec, r.Clone(ctx))
		if rec.Code != old.Code || !bytes.Equal(rec.Body.Bytes(), old.Body.Bytes()) {
			s.Diff(r.URL.Path, old.Code, rec.Code)
		}
	}()
}

func TestShadowComparesReadsOnly(t *testing.T) {
	say := func(txt string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, txt) })
	}
	var mu sync.Mutex
	var diffs []string
	s := &Shadow{Old: say("a"), New: say("b"), Timeout: time.Second, Diff: func(p string, _, _ int) {
		mu.Lock()
		defer mu.Unlock()
		diffs = append(diffs, p)
	}}
	for _, m := range []string{"GET", "POST"} {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(m, "/shows/42", nil))
		if rec.Body.String() != "a" {
			t.Fatalf("served %q", rec.Body)
		}
	}
	s.wg.Wait()
	if len(diffs) != 1 {
		t.Fatalf("only one difference expected, the GET one: %v", diffs)
	}
}
