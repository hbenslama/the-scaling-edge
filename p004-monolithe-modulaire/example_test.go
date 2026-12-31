package boundaries_test

import (
	"fmt"
	"os"
	"path/filepath"

	b "github.com/hbenslama/the-scaling-edge/p004-monolithe-modulaire"
)

// Dans le dépôt de Scena, ce test tourne en CI : une violation casse
// le build.
func Example() {
	root, _ := os.MkdirTemp("", "scena")
	defer os.RemoveAll(root)
	put := func(rel, src string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(src), 0o644)
	}
	put("modules/payments/refund.go", `package payments
import "github.com/scena/app/modules/ticketing"
var _ = ticketing.Order{}`)

	rules := b.Rules{
		"ticketing": {"catalog", "payments"}, // appelle le paiement
		"payments":  {},                      // ne connaît personne
	}
	v, _ := b.Check(root, "github.com/scena/app", rules)
	for _, x := range v {
		fmt.Printf("%s -> %s (%s)\n", x.From, x.To, x.File)
	}
	// Output: payments -> ticketing (payments/refund.go)
}
