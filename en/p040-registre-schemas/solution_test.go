package schema

import "testing"

// Solution to the exercise of entry P040. Statement and explanation:
// solutions/, at the root of the repository.

// Forward : readers still on the old schema can read new messages.
// It is the "backward" check with the roles swapped.
func Forward(old, next Schema) error { return Backward(next, old) }

func TestForward(t *testing.T) {
	old := Schema{"id": {Type: "string"}, "note": {Type: "string", HasDefault: true}}
	cases := []struct {
		name string
		next Schema
		ok   bool
	}{
		{"field added, even without a default", Schema{"id": {Type: "string"}, "note": {Type: "string"}, "seat": {Type: "string"}}, true},
		{"field with a default removed", Schema{"id": {Type: "string"}}, true},
		{"required field removed", Schema{"note": {Type: "string"}}, false},
		{"type changed", Schema{"id": {Type: "int"}, "note": {Type: "string"}}, false},
	}
	for _, c := range cases {
		if err := Forward(old, c.next); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
