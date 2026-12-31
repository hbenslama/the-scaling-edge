package humain

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P128. Énoncé et explication :
// corriges/, à la racine du dépôt.

// ApproveGroup : une décision pour des actions de même nature et de même risque.
// Tout est vérifié avant d'exécuter quoi que ce soit ; chaque action garde sa trace.
func (q *Queue) ApproveGroup(ids []string, who string, now time.Time) error {
	if len(ids) == 0 || len(ids) > 10 {
		return errors.New("de 1 à 10 actions")
	}
	kind := func(what string) string { k, _, _ := strings.Cut(what, ":"); return k }
	var first *Action
	for _, id := range ids {
		a, ok := q.items[id]
		if !ok || a.Done || now.After(a.Expires) || a.By == who || !q.Approvers[who] {
			return fmt.Errorf("%s: ne peut pas être validée", id)
		}
		if first == nil {
			first = a
		}
		if a.Risk != first.Risk || kind(a.What) != kind(first.What) {
			return fmt.Errorf("%s: nature ou risque différent", id)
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
		t.Fatal("une suppression ne se glisse pas dans un lot de remboursements")
	}
	if err := q.ApproveGroup(ids, "lea", now); err != nil || ran != 10 {
		t.Fatal(err, ran)
	}
	if q.items["r3"].ApprovedBy != "lea" || q.ApproveGroup(ids, "lea", now) == nil {
		t.Fatal("trace ou double exécution")
	}
}
