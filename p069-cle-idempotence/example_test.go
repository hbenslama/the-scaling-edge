package idempotency_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p069-cle-idempotence"
)

func Example() {
	s := idempotency.NewStore()
	charges := 0
	charge := func() (string, error) {
		charges++
		return fmt.Sprintf("paiement pay_%d accepté", charges), nil
	}
	key := "cmd-8812-paiement"
	body := []byte(`{"montant": 9000}`)

	r1, _ := s.Do(key, body, charge)
	r2, _ := s.Do(key, body, charge) // le client réessaie après un délai
	fmt.Println(r1, "|", r2, "| débits :", charges)

	_, err := s.Do(key, []byte(`{"montant": 4500}`), charge)
	fmt.Println(err)
	// Output:
	// paiement pay_1 accepté | paiement pay_1 accepté | débits : 1
	// clé déjà utilisée pour une autre requête
}
