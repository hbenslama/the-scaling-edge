// Package depth implémente le pattern P084 Défense en profondeur du livre
// The Scaling Edge : plusieurs barrières indépendantes, chacune capable
// d'arrêter seule l'attaque que les autres ont laissée passer.
// Code compagnon testé : go test -race ./...
package depth

type Request struct {
	FromInternet bool
	TokenValid   bool
	Role         string
	Action       string
	Rows         int // lignes demandées
}

type Layer struct {
	Name    string
	Enabled bool
	Block   func(Request) bool
}

// Evaluate renvoie la première barrière active qui arrête la requête.
func Evaluate(layers []Layer, r Request) (string, bool) {
	for _, l := range layers {
		if l.Enabled && l.Block(r) { // ① chacune décide seule
			return l.Name, true
		}
	}
	return "", false // ② passée : toutes les barrières ont cédé
}

// Scena : quatre barrières devant l'export des clients.
func Scena() []Layer {
	return []Layer{
		{"réseau : pas d'accès direct depuis internet", true,
			func(r Request) bool { return r.FromInternet }},
		{"identité : jeton valide", true,
			func(r Request) bool { return !r.TokenValid }},
		{"autorisation : rôle admin pour l'export", true,
			func(r Request) bool {
				return r.Action == "export" && r.Role != "admin"
			}},
		{"volume : 1 000 lignes au plus", true, // ③ limite le butin
			func(r Request) bool { return r.Rows > 1000 }},
	}
}
