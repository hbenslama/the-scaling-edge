package passerelle_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p121-passerelle-llm"
)

type fake struct {
	name string
	down bool
}

func (f fake) Name() string { return f.name }

func (f fake) Complete(_ context.Context, p string) (string, int, error) {
	if f.down {
		return "", 0, errors.New("529 surchargé")
	}
	return "réponse de " + f.name, 600, nil
}

func Example() {
	g := &passerelle.Gateway{
		Providers: []passerelle.Provider{fake{"principal", true},
			fake{"secours", false}},
		Quota: map[string]int{"support": 1000},
		Log:   func(s string) { fmt.Println(s) },
	}
	ctx := context.Background()
	for range 3 {
		if _, err := g.Complete(ctx, "support", "Résume ce ticket"); err != nil {
			fmt.Println("refusé :", err)
		}
	}
	// Output:
	// équipe=support fournisseur=principal erreur=529 surchargé
	// équipe=support fournisseur=secours jetons=600
	// équipe=support fournisseur=principal erreur=529 surchargé
	// équipe=support fournisseur=secours jetons=600
	// équipe=support refus=quota
	// refusé : quota de jetons atteint
}
