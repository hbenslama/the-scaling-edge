package envelope_test

import (
	"bytes"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p087-chiffrement"
)

func Example() {
	kms := envelope.NewKMS()
	kms.Create("tickets-2026")
	ticket := []byte("Ticket ord-81, row F, seat 12")

	obj, _ := kms.Encrypt("tickets-2026", ticket)
	fmt.Println("stored in clear:", bytes.Contains(obj.Ciphertext, ticket))

	kms.Create("tickets-2027") // yearly rotation of the master key
	obj2, _ := kms.Rewrap(obj, "tickets-2027")
	kms.Disable("tickets-2026")
	plain, err := kms.Decrypt(obj2)
	fmt.Println(string(plain), "|", err)
	same := bytes.Equal(obj.Ciphertext, obj2.Ciphertext)
	fmt.Println("data re-encrypted:", !same)
	_, err = kms.Decrypt(obj)
	fmt.Println("old envelope:", err)
	// Output:
	// stored in clear: false
	// Ticket ord-81, row F, seat 12 | <nil>
	// data re-encrypted: false
	// old envelope: master key unknown or disabled
}
