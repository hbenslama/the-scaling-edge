// Package bridge implémente le pattern P093 Modèle pont du livre The
// Scaling Edge : le modèle d'isolation se choisit couche par couche et
// offre par offre, au lieu d'être le même partout.
// Code compagnon testé : go test -race ./...
package bridge

type Model string

const (
	Silo Model = "silo"
	Pool Model = "pool"
)

type Layer string

const (
	Front   Layer = "frontal"
	Compute Layer = "calcul"
	Data    Layer = "données"
	Keys    Layer = "clés"
)

// matrix : la décision d'architecture, écrite une fois.
var matrix = map[string]map[Layer]Model{
	"gratuit": {Front: Pool, Compute: Pool, Data: Pool, Keys: Pool},
	"pro":     {Front: Pool, Compute: Pool, Data: Pool, Keys: Silo}, // ①
	"entreprise": {
		Front: Pool, Compute: Silo, Data: Silo, Keys: Silo, // ②
	},
}

// Resolve dit comment une couche est isolée pour une offre donnée.
func Resolve(tier string, l Layer) Model {
	if m, ok := matrix[tier][l]; ok {
		return m
	}
	return Silo // ③ offre ou couche inconnue : le choix le plus prudent
}
