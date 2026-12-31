package secrets_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p086-secrets"
)

func Example() {
	now := time.Unix(0, 0)
	r := &secrets.Rotator{Grace: 24 * time.Hour}
	r.Rotate([]byte("v1-read-from-the-vault"), now)

	msg := []byte(`{"order":"ord-81","status":"paid"}`)
	old := r.Sign(msg) // a partner still signs with v1

	r.Rotate([]byte("v2-read-from-the-vault"), now.Add(time.Hour))
	later, nextDay := now.Add(2*time.Hour), now.Add(26*time.Hour)
	fmt.Println("v1 during the grace period:", r.Verify(msg, old, later))
	fmt.Println("v1 the next day:", r.Verify(msg, old, nextDay))
	fmt.Println("v2:", r.Verify(msg, r.Sign(msg), nextDay))
	// Output:
	// v1 during the grace period: true
	// v1 the next day: false
	// v2: true
}
