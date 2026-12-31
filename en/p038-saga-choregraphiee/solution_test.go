package choreo

import "testing"

// Solution to the exercise of entry P038. Statement and explanation:
// solutions/, at the root of the repository.

func TestLoyaltyJoinsWithoutTouchingAnyone(t *testing.T) {
	b := NewBus()
	Wire(b, func(order string) bool { return order != "ko" }) // unchanged
	points := map[string]int{}
	b.On("payment.succeeded", func(e Event) { points[e.Order] = 10 }) // the new service
	b.Publish(Event{"order.placed", "ord-1"})
	b.Publish(Event{"order.placed", "ko"})
	b.Drain()
	if len(points) != 1 || points["ord-1"] != 10 {
		t.Fatalf("%v", points)
	}
}
