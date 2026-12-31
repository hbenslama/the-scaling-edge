// Package batch implémente le pattern P059 Regroupement des appels du
// livre The Scaling Edge : comme DataLoader, les chargements demandés
// pendant un tour sont réunis en une seule requête.
// Code compagnon testé : go test -race ./...
package batch

// BatchFn charge plusieurs clés d'un coup : WHERE id = ANY($1).
type BatchFn func(keys []string) map[string]string

// Value est remplie au moment de l'envoi du lot.
type Value struct{ V string }

type Loader struct {
	fn      BatchFn
	pending map[string][]*Value
	order   []string
	Calls   int
}

func New(fn BatchFn) *Loader {
	return &Loader{fn: fn, pending: map[string][]*Value{}}
}

// Load ne charge rien : il note la clé et rend une promesse.
func (l *Loader) Load(key string) *Value {
	v := &Value{}
	if _, ok := l.pending[key]; !ok {
		l.order = append(l.order, key) // ① chaque clé une seule fois
	}
	l.pending[key] = append(l.pending[key], v)
	return v
}

// Dispatch envoie le lot : une requête pour toutes les clés notées.
func (l *Loader) Dispatch() {
	if len(l.order) == 0 {
		return
	}
	l.Calls++
	got := l.fn(l.order) // ② une seule requête
	for k, vs := range l.pending {
		for _, v := range vs {
			v.V = got[k] // ③ chaque appelant reçoit sa valeur
		}
	}
	l.pending, l.order = map[string][]*Value{}, nil
}
