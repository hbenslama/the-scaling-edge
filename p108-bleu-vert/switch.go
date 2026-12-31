// Package bleuvert implémente le pattern P108 Déploiement bleu-vert du
// livre The Scaling Edge : deux environnements complets, un seul reçoit
// le trafic ; la bascule et le retour arrière changent un pointeur.
// Code compagnon testé : go test -race ./...
package bleuvert

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

// Env : un environnement complet, bleu ou vert.
type Env struct {
	Name  string
	URL   *url.URL
	proxy http.Handler
}

// NewEnv prépare le proxy vers un environnement.
func NewEnv(name string, u *url.URL) *Env {
	return &Env{Name: name, URL: u,
		proxy: httputil.NewSingleHostReverseProxy(u)}
}

// Router envoie tout le trafic vers l'environnement actif.
type Router struct {
	live, idle atomic.Pointer[Env]
}

// NewRouter démarre avec live en service et idle en attente.
func NewRouter(live, idle *Env) *Router {
	r := &Router{}
	r.live.Store(live)
	r.idle.Store(idle)
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.live.Load().proxy.ServeHTTP(w, req) // ① une seule lecture atomique
}

// Switch bascule vers l'environnement en attente s'il est sain.
func (r *Router) Switch(c *http.Client) error {
	next := r.idle.Load()
	resp, err := c.Get(next.URL.String() + "/sante") // ② test avant
	if err != nil {
		return fmt.Errorf("%s injoignable : %w", next.Name, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s non prêt : statut %d", next.Name,
			resp.StatusCode)
	}
	prev := r.live.Swap(next) // ③ la bascule est instantanée
	r.idle.Store(prev)        // ④ l'ancien reste prêt pour le retour
	return nil
}

// Live renvoie le nom de l'environnement en service.
func (r *Router) Live() string {
	return r.live.Load().Name
}
