package claim_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p026-ticket-vestiaire"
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
	// A stadium seat map: 3 MB, too large for the queue.
	plan := bytes.Repeat([]byte("seat;"), 500_000)
	m, _ := claim.Check(ctx, s, plan, 256*1024)
	b, _ := json.Marshal(m)
	fmt.Println("message size:", len(b), "bytes")
	got, err := claim.Redeem(ctx, s, m)
	fmt.Println("content retrieved:", len(got), "bytes", err)
	// Output:
	// message size: 157 bytes
	// content retrieved: 2500000 bytes <nil>
}
