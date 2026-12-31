// Package batch implements the P059 Request Batching pattern from the book
// The Scaling Edge: like DataLoader, the loads requested during one tick
// are gathered into a single query.
// Tested companion code: go test -race ./...
package batch

// BatchFn loads several keys at once: WHERE id = ANY($1).
type BatchFn func(keys []string) map[string]string

// Value is filled when the batch is sent.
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

// Load loads nothing: it records the key and returns a promise.
func (l *Loader) Load(key string) *Value {
	v := &Value{}
	if _, ok := l.pending[key]; !ok {
		l.order = append(l.order, key) // ① each key only once
	}
	l.pending[key] = append(l.pending[key], v)
	return v
}

// Dispatch sends the batch: one query for every recorded key.
func (l *Loader) Dispatch() {
	if len(l.order) == 0 {
		return
	}
	l.Calls++
	got := l.fn(l.order) // ② a single query
	for k, vs := range l.pending {
		for _, v := range vs {
			v.V = got[k] // ③ each caller receives its value
		}
	}
	l.pending, l.order = map[string][]*Value{}, nil
}
