package depth_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p084-defense-profondeur"
)

func Example() {
	// Un poste interne compromis, avec le jeton volé d'un agent du support.
	attack := depth.Request{TokenValid: true, Role: "support",
		Action: "export", Rows: 2_000_000}

	layers := depth.Scena()
	by, _ := depth.Evaluate(layers, attack)
	fmt.Println("arrêtée par :", by)

	layers[2].Enabled = false // une erreur de configuration de l'autorisation
	by, _ = depth.Evaluate(layers, attack)
	fmt.Println("autorisation défaillante, arrêtée par :", by)
	// Output:
	// arrêtée par : autorisation : rôle admin pour l'export
	// autorisation défaillante, arrêtée par : volume : 1 000 lignes au plus
}
