package envelope_test

import (
	"bytes"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p087-chiffrement"
)

func Example() {
	kms := envelope.NewKMS()
	kms.Create("billets-2026")
	ticket := []byte("Billet cmd-81, rang F, place 12")

	obj, _ := kms.Encrypt("billets-2026", ticket)
	fmt.Println("stocké en clair :", bytes.Contains(obj.Ciphertext, ticket))

	kms.Create("billets-2027") // rotation annuelle de la clé maîtresse
	obj2, _ := kms.Rewrap(obj, "billets-2027")
	kms.Disable("billets-2026")
	plain, err := kms.Decrypt(obj2)
	fmt.Println(string(plain), "|", err)
	same := bytes.Equal(obj.Ciphertext, obj2.Ciphertext)
	fmt.Println("données rechiffrées :", !same)
	_, err = kms.Decrypt(obj)
	fmt.Println("ancienne enveloppe :", err)
	// Output:
	// stocké en clair : false
	// Billet cmd-81, rang F, place 12 | <nil>
	// données rechiffrées : false
	// ancienne enveloppe : clé maîtresse inconnue ou désactivée
}
