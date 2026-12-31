package idempotency_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p069-cle-idempotence"
)

func Example() {
	s := idempotency.NewStore()
	charges := 0
	charge := func() (string, error) {
		charges++
		return fmt.Sprintf("payment pay_%d accepted", charges), nil
	}
	key := "ord-8812-payment"
	body := []byte(`{"amount": 9000}`)

	r1, _ := s.Do(key, body, charge)
	r2, _ := s.Do(key, body, charge) // the client retries after a timeout
	fmt.Println(r1, "|", r2, "| charges:", charges)

	_, err := s.Do(key, []byte(`{"amount": 4500}`), charge)
	fmt.Println(err)
	// Output:
	// payment pay_1 accepted | payment pay_1 accepted | charges: 1
	// key already used for another request
}
