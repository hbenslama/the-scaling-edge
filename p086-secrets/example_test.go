package secrets_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p086-secrets"
)

func Example() {
	now := time.Unix(0, 0)
	r := &secrets.Rotator{Grace: 24 * time.Hour}
	r.Rotate([]byte("v1-lu-dans-le-coffre"), now)

	msg := []byte(`{"commande":"cmd-81","statut":"payée"}`)
	old := r.Sign(msg) // un partenaire signe encore avec v1

	r.Rotate([]byte("v2-lu-dans-le-coffre"), now.Add(time.Hour))
	later, nextDay := now.Add(2*time.Hour), now.Add(26*time.Hour)
	fmt.Println("v1 pendant la grâce :", r.Verify(msg, old, later))
	fmt.Println("v1 le lendemain :", r.Verify(msg, old, nextDay))
	fmt.Println("v2 :", r.Verify(msg, r.Sign(msg), nextDay))
	// Output:
	// v1 pendant la grâce : true
	// v1 le lendemain : false
	// v2 : true
}
