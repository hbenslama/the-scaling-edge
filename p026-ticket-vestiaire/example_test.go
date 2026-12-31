package claim_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p026-ticket-vestiaire"
)

type bucket map[string][]byte

func (b bucket) Put(_ context.Context, k string, d []byte) error {
	b[k] = d
	return nil
}
func (b bucket) Get(_ context.Context, k string) ([]byte, error) {
	return b[k], nil
}

func Example() {
	ctx := context.Background()
	s := bucket{}
	// Le plan de salle d'un stade : 3 Mo, trop gros pour la file.
	plan := bytes.Repeat([]byte("siège;"), 500_000)
	m, _ := claim.Check(ctx, s, plan, 256*1024)
	b, _ := json.Marshal(m)
	fmt.Println("taille du message :", len(b), "octets")
	got, err := claim.Redeem(ctx, s, m)
	fmt.Println("contenu récupéré :", len(got), "octets", err)
	// Output:
	// taille du message : 157 octets
	// contenu récupéré : 3500000 octets <nil>
}
