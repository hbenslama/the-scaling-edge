package rls_test

import (
	"context"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p096-securite-ligne"
)

func Example() {
	var db rls.Store
	lyon := rls.WithTenant(context.Background(), "lyon")
	paris := rls.WithTenant(context.Background(), "paris")

	db.Insert(lyon, rls.Order{ID: "cmd-1", Amount: 90})
	db.Insert(lyon, rls.Order{ID: "cmd-2", Amount: 45})
	db.Insert(paris, rls.Order{ID: "cmd-3", Amount: 300})

	// Le développeur « oublie » le filtre : la base l'applique quand même.
	rows, _ := db.List(lyon)
	fmt.Println("lyon voit", len(rows), "commandes")

	err := db.Insert(lyon, rls.Order{Tenant: "paris", ID: "cmd-4"})
	fmt.Println("écrire chez paris :", err)

	_, err = db.List(context.Background()) // un job sans contexte client
	fmt.Println("sans client :", err)
	// Output:
	// lyon voit 2 commandes
	// écrire chez paris : ligne d'un autre client
	// sans client : aucun client dans le contexte
}
