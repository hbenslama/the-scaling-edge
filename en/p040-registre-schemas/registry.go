// Package schema implements the P040 Schema Registry and Evolution pattern
// from the book The Scaling Edge: each new version of an event is checked
// before publication; an incompatible change is refused.
// Tested companion code: go test -race ./...
package schema

import (
	"fmt"
	"sync"
)

type Field struct {
	Type       string // "string", "int", "bool"...
	HasDefault bool
}

type Schema map[string]Field

// Registry keeps the successive versions of each subject.
type Registry struct {
	mu       sync.Mutex
	subjects map[string][]Schema
}

func NewRegistry() *Registry {
	return &Registry{subjects: map[string][]Schema{}}
}

// Backward: can consumers on the new schema still read
// the old events?
func Backward(old, next Schema) error {
	for name, f := range next {
		o, existed := old[name]
		switch {
		case !existed && !f.HasDefault: // ① new required field
			return fmt.Errorf("field %q added without a default", name)
		case existed && o.Type != f.Type: // ② type changed
			return fmt.Errorf("field %q: %s became %s", name, o.Type, f.Type)
		}
	}
	return nil // ③ removing a field is allowed in this mode
}

// Register records a version if it is compatible with the
// previous one, and returns its number.
func (r *Registry) Register(subject string, s Schema) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	versions := r.subjects[subject]
	if n := len(versions); n > 0 {
		if err := Backward(versions[n-1], s); err != nil {
			return 0, fmt.Errorf("%s v%d rejected: %w", subject, n+1, err)
		}
	}
	r.subjects[subject] = append(versions, s)
	return len(versions) + 1, nil
}
