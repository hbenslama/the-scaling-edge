// Package bridge implements the P093 Bridge Model pattern from the book
// The Scaling Edge: the isolation model is chosen layer by layer and plan
// by plan, instead of being the same everywhere.
// Tested companion code: go test -race ./...
package bridge

type Model string

const (
	Silo Model = "silo"
	Pool Model = "pool"
)

type Layer string

const (
	Front   Layer = "front"
	Compute Layer = "compute"
	Data    Layer = "data"
	Keys    Layer = "keys"
)

// matrix: the architecture decision, written once.
var matrix = map[string]map[Layer]Model{
	"free": {Front: Pool, Compute: Pool, Data: Pool, Keys: Pool},
	"pro":  {Front: Pool, Compute: Pool, Data: Pool, Keys: Silo}, // ①
	"enterprise": {
		Front: Pool, Compute: Silo, Data: Silo, Keys: Silo, // ②
	},
}

// Resolve says how a layer is isolated for a given plan.
func Resolve(tier string, l Layer) Model {
	if m, ok := matrix[tier][l]; ok {
		return m
	}
	return Silo // ③ unknown plan or layer: the safest choice
}
