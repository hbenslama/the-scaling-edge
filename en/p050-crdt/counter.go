// Package crdt implements the P050 Eventual Consistency and CRDTs pattern
// from the book The Scaling Edge: a counter of waiting list sign-ups, kept
// in each region without coordination, that converges on merge.
// Tested companion code: go test -race ./...
package crdt

// PNCounter: a counter that can go up and down (PN-Counter).
type PNCounter struct {
	node string
	p, n map[string]int64
}

func New(node string) *PNCounter {
	return &PNCounter{node: node, p: map[string]int64{}, n: map[string]int64{}}
}

// Inc and Dec only write to the local region's slot.
func (c *PNCounter) Inc() { c.p[c.node]++ } // ① no coordination
func (c *PNCounter) Dec() { c.n[c.node]++ }

// Merge keeps the maximum, slot by slot: commutative, associative,
// idempotent.
func (c *PNCounter) Merge(o *PNCounter) {
	for k, v := range o.p {
		c.p[k] = max(c.p[k], v) // ② the maximum, never the sum
	}
	for k, v := range o.n {
		c.n[k] = max(c.n[k], v)
	}
}

// Value adds up the slots of every region.
func (c *PNCounter) Value() int64 {
	var v int64
	for _, x := range c.p {
		v += x
	}
	for _, x := range c.n {
		v -= x // ③ removals stay counted separately
	}
	return v
}
