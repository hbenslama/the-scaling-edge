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

// Corrigé de l'exercice de la fiche P007. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Shadow sert l'ancien système et compare, en arrière-plan, la réponse du nouveau.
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
	w.Write(old.Body.Bytes()) // ① le client ne voit que l'ancien
	if r.Method != http.MethodGet {
		return // ② jamais d'écriture en double
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), s.Timeout)
		defer cancel() // ③ le délai du neuf ne dépend pas du client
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
			t.Fatalf("servi %q", rec.Body)
		}
	}
	s.wg.Wait()
	if len(diffs) != 1 {
		t.Fatalf("un seul écart attendu, celui du GET: %v", diffs)
	}
}
