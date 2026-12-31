package audit

import "testing"

// Solution to the exercise of entry P090. Statement and explanation:
// solutions/, at the root of the repository.

// Anchor : what gets published elsewhere, the log's length and its head's hash.
type Anchor struct {
	Len  int
	Head string
}

func (l *Log) Anchor() Anchor { return Anchor{len(l.Entries), l.Head()} }

// Matches verifies the chain, then that the anchored entry is still in place.
func (l *Log) Matches(a Anchor) bool {
	if l.Verify() != -1 || len(l.Entries) < a.Len {
		return false
	}
	return a.Len == 0 || l.Entries[a.Len-1].Hash == a.Head
}

func TestRemovedTailIsDetected(t *testing.T) {
	l := &Log{}
	for _, a := range []string{"login", "refund", "export"} {
		l.Append("agent-17", a)
	}
	a := l.Anchor()
	l.Append("agent-3", "login")
	if !l.Matches(a) {
		t.Fatal("a growing log still matches")
	}
	l.Entries = l.Entries[:2] // the agent erases their export
	if l.Verify() != -1 {
		t.Fatal("the chain alone sees nothing")
	}
	if l.Matches(a) {
		t.Fatal("the removed tail must be detected")
	}
	l.Append("agent-17", "logout") // then fills the gap
	if l.Matches(a) {
		t.Fatal("the replaced entry must be detected")
	}
}
