package async

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Solution to the exercise of entry P028. Statement and explanation:
// solutions/, at the root of the repository.

// Jobs : each export has its own context; DELETE /reports/{id} cancels it.
type Jobs struct {
	mu     sync.Mutex
	cancel map[string]context.CancelFunc
	status map[string]string
	wg     sync.WaitGroup
}

func (j *Jobs) Start(id string, batches int, batch func(ctx context.Context, n int)) {
	ctx, cancel := context.WithCancel(context.Background())
	j.mu.Lock()
	j.cancel[id], j.status[id] = cancel, "running"
	j.mu.Unlock()
	j.wg.Add(1)
	go func() {
		defer j.wg.Done()
		end := "done"
		for n := range batches {
			if ctx.Err() != nil { // ① checked between two batches
				end = "canceled"
				break
			}
			batch(ctx, n)
		}
		j.mu.Lock()
		j.status[id] = end
		j.mu.Unlock()
	}()
}

func (j *Jobs) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/reports/")
	j.mu.Lock()
	defer j.mu.Unlock()
	cancel, ok := j.cancel[id]
	switch {
	case !ok:
		http.NotFound(w, r)
	case r.Method == http.MethodDelete:
		cancel() // ② no effect if the export is over: DELETE stays idempotent
		w.WriteHeader(http.StatusAccepted)
	default:
		fmt.Fprintf(w, `{"status":%q}`, j.status[id])
	}
}

func TestDeleteStopsTheExport(t *testing.T) {
	j := &Jobs{cancel: map[string]context.CancelFunc{}, status: map[string]string{}}
	ran, step := 0, make(chan bool)
	j.Start("r1", 1000, func(context.Context, int) { ran++; step <- true; <-step })
	call := func(m string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		j.ServeHTTP(rec, httptest.NewRequest(m, "/reports/r1", nil))
		return rec
	}
	<-step
	if rec := call("DELETE"); rec.Code != 202 {
		t.Fatal(rec.Code)
	}
	step <- true
	j.wg.Wait()
	if ran != 1 || !strings.Contains(call("GET").Body.String(), "canceled") {
		t.Fatalf("%d batches, %s", ran, call("GET").Body)
	}
	if rec := call("DELETE"); rec.Code != 202 {
		t.Fatal("second DELETE")
	}
}
