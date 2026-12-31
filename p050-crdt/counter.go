// Package crdt implémente le pattern P050 Cohérence à terme et CRDT du
// livre The Scaling Edge : un compteur d'inscriptions en liste d'attente,
// tenu dans chaque région sans coordination, qui converge à la fusion.
// Code compagnon testé : go test -race ./...
package crdt

// PNCounter : compteur incrémentable et décrémentable (PN-Counter).
type PNCounter struct {
	node string
	p, n map[string]int64
}

func New(node string) *PNCounter {
	return &PNCounter{node: node, p: map[string]int64{}, n: map[string]int64{}}
}

// Inc et Dec n'écrivent que dans la case de la région locale.
func (c *PNCounter) Inc() { c.p[c.node]++ } // ① aucune coordination
func (c *PNCounter) Dec() { c.n[c.node]++ }

// Merge garde, case par case, le maximum : commutatif, associatif,
// idempotent.
func (c *PNCounter) Merge(o *PNCounter) {
	for k, v := range o.p {
		c.p[k] = max(c.p[k], v) // ② le maximum, jamais la somme
	}
	for k, v := range o.n {
		c.n[k] = max(c.n[k], v)
	}
}

// Value additionne les cases de toutes les régions.
func (c *PNCounter) Value() int64 {
	var v int64
	for _, x := range c.p {
		v += x
	}
	for _, x := range c.n {
		v -= x // ③ les retraits restent comptés à part
	}
	return v
}
