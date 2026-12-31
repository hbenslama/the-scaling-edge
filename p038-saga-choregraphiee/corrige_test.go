package choreo

import "testing"

// Corrigé de l'exercice de la fiche P038. Énoncé et explication :
// corriges/, à la racine du dépôt.

func TestLoyaltyJoinsWithoutTouchingAnyone(t *testing.T) {
	b := NewBus()
	Wire(b, func(order string) bool { return order != "ko" }) // inchangé
	points := map[string]int{}
	b.On("payment.succeeded", func(e Event) { points[e.Order] = 10 }) // le nouveau service
	b.Publish(Event{"order.placed", "ord-1"})
	b.Publish(Event{"order.placed", "ko"})
	b.Drain()
	if len(points) != 1 || points["ord-1"] != 10 {
		t.Fatalf("%v", points)
	}
}
