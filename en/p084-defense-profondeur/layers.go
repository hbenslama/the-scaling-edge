// Package depth implements the P084 Defense in Depth pattern from the book
// The Scaling Edge: several independent barriers, each able to stop on its
// own the attack the others let through.
// Tested companion code: go test -race ./...
package depth

type Request struct {
	FromInternet bool
	TokenValid   bool
	Role         string
	Action       string
	Rows         int // rows requested
}

type Layer struct {
	Name    string
	Enabled bool
	Block   func(Request) bool
}

// Evaluate returns the first active barrier that stops the request.
func Evaluate(layers []Layer, r Request) (string, bool) {
	for _, l := range layers {
		if l.Enabled && l.Block(r) { // ① each decides on its own
			return l.Name, true
		}
	}
	return "", false // ② through: every barrier gave way
}

// Scena: four barriers in front of the customer export.
func Scena() []Layer {
	return []Layer{
		{"network: no direct access from the internet", true,
			func(r Request) bool { return r.FromInternet }},
		{"identity: valid token", true,
			func(r Request) bool { return !r.TokenValid }},
		{"authorization: admin role for export", true,
			func(r Request) bool {
				return r.Action == "export" && r.Role != "admin"
			}},
		{"volume: 1,000 rows at most", true, // ③ limits the loot
			func(r Request) bool { return r.Rows > 1000 }},
	}
}
