package slo

// Window : un taux d'erreur mesuré sur une fenêtre de temps.
type Window struct {
	Good, Total int
}

// Rule : une règle à deux fenêtres, la longue pour la certitude, la
// courte pour savoir si cela dure encore.
type Rule struct {
	Name        string
	Burn        float64
	Long, Short string // pour l'affichage
}

// Rules : les seuils recommandés pour une fenêtre de 30 jours.
var Rules = []Rule{
	{"page", 14.4, "1 h", "5 min"}, // ⑤ 2 % du budget en 1 h
	{"page", 6, "6 h", "30 min"},   // 5 % en 6 h
	{"ticket", 1, "3 j", "6 h"},    // 10 % en 3 jours
}

// Evaluate déclenche la première règle dont les deux fenêtres brûlent
// au-dessus du seuil.
func (s SLO) Evaluate(long, short []Window) (string, bool) {
	for i, r := range Rules {
		if s.BurnRate(long[i].Good, long[i].Total) >= r.Burn &&
			s.BurnRate(short[i].Good, short[i].Total) >= r.Burn { // ⑥
			return r.Name + " : " + r.Long + " et " + r.Short, true
		}
	}
	return "", false
}
