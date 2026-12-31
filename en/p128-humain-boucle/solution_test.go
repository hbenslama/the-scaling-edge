package human

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Solution to the exercise of entry P128. Statement and explanation:
// solutions/, at the root of the repository.

// ApproveGroup : one decision for actions of the same kind and risk.
// Everything is checked before executing anything; each action keeps its trail.
func (q *Queue) ApproveGroup(ids []string, who string, now time.Time) error {
	if len(ids) == 0 || len(ids) > 10 {
		return errors.New("from 1 to 10 actions")
	}
	kind := func(what string) string { k, _, _ := strings.Cut(what, ":"); return k }
	var first *Action
	for _, id := range ids {
		a, ok := q.items[id]
		if !ok || a.Done || now.After(a.Expires) || a.By == who || !q.Approvers[who] {
			return fmt.Errorf("%s: cannot be approved", id)
		}
		if first == nil {
			first = a
		}
		if a.Risk != first.Risk || kind(a.What) != kind(first.What) {
			return fmt.Errorf("%s: different kind or risk", id)
		}
	}
	for _, id := range ids {
		if err := q.Approve(id, who, now); err != nil {
			return err
		}
	}
	return nil
}

func TestTenRefundsOneDecision(t *testing.T) {
	now := time.Unix(1000, 0)
	ran := 0
	q := &Queue{Approvers: map[string]bool{"lea": true}, Log: func(string) {}, Run: func(Action) error { ran++; return nil }}
	var ids []string
	for i := range 10 {
		id := fmt.Sprint("r", i)
		ids = append(ids, id)
		q.Propose(Action{ID: id, By: "agent", What: fmt.Sprintf("refund: ord-%d", i), Risk: 2, Expires: now.Add(time.Hour)})
	}
	q.Propose(Action{ID: "x", By: "agent", What: "delete: account 7", Risk: 2, Expires: now.Add(time.Hour)})
	if q.ApproveGroup([]string{"r0", "x"}, "lea", now) == nil || ran != 0 {
		t.Fatal("a deletion does not slip into a batch of refunds")
	}
	if err := q.ApproveGroup(ids, "lea", now); err != nil || ran != 10 {
		t.Fatal(err, ran)
	}
	if q.items["r3"].ApprovedBy != "lea" || q.ApproveGroup(ids, "lea", now) == nil {
		t.Fatal("trail or double execution")
	}
}
