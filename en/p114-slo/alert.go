package slo

// Window: an error rate measured over a time window.
type Window struct {
	Good, Total int
}

// Rule: a two-window rule, the long one for certainty, the
// short one to know whether it is still going on.
type Rule struct {
	Name        string
	Burn        float64
	Long, Short string // for display
}

// Rules: the recommended thresholds for a 30-day window.
var Rules = []Rule{
	{"page", 14.4, "1h", "5m"}, // ⑤ 2% of the budget in 1 hour
	{"page", 6, "6h", "30m"},   // 5% in 6 hours
	{"ticket", 1, "3d", "6h"},  // 10% in 3 days
}

// Evaluate fires the first rule whose two windows both burn above the
// threshold.
func (s SLO) Evaluate(long, short []Window) (string, bool) {
	for i, r := range Rules {
		if s.BurnRate(long[i].Good, long[i].Total) >= r.Burn &&
			s.BurnRate(short[i].Good, short[i].Total) >= r.Burn { // ⑥
			return r.Name + ": " + r.Long + " and " + r.Short, true
		}
	}
	return "", false
}
