// Package async implémente le pattern P028 Requête et réponse asynchrones
// du livre The Scaling Edge : 202 Accepted tout de suite, une adresse de
// suivi, puis le résultat quand il est prêt.
// Code compagnon testé : go test -race ./...
package async

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type job struct {
	done   bool
	result string
}

// Server : POST /reports lance, GET /reports/{id} suit.
type Server struct {
	Work func(id string) string // le traitement long
	mu   sync.Mutex
	jobs map[string]*job
	seq  int
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, _ := strings.CutPrefix(r.URL.Path, "/reports/")
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/reports":
		s.start(w)
	case r.Method == http.MethodGet && id != "":
		s.status(w, id)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) start(w http.ResponseWriter) {
	s.mu.Lock()
	if s.jobs == nil {
		s.jobs = map[string]*job{}
	}
	s.seq++
	id := fmt.Sprint("r", s.seq)
	j := &job{}
	s.jobs[id] = j
	s.mu.Unlock()
	go func() { // ① en production : un message dans une file (P021)
		res := s.Work(id)
		s.mu.Lock()
		j.done, j.result = true, res
		s.mu.Unlock()
	}()
	w.Header().Set("Location", "/reports/"+id) // ② où suivre
	w.Header().Set("Retry-After", "5")
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) status(w http.ResponseWriter, id string) {
	s.mu.Lock()
	j, ok := s.jobs[id]
	done, res := ok && j.done, ""
	if done {
		res = j.result
	}
	s.mu.Unlock()
	switch {
	case !ok:
		http.NotFound(w, nil)
	case !done:
		w.Header().Set("Retry-After", "5") // ③ revenir plus tard
		fmt.Fprint(w, `{"status":"running"}`)
	default:
		fmt.Fprintf(w, `{"status":"done","url":%q}`, res) // ④
	}
}
