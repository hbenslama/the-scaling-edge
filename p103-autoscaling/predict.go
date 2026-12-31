package autoscaling

// Forecast prépare la capacité d'une heure à partir des semaines passées
// à la même heure, avec une marge, et un plancher donné par la réactive.
func Forecast(sameHourPastWeeks []float64, perInstance, margin float64,
	reactive int) int {
	peak := 0.0
	for _, v := range sameHourPastWeeks {
		peak = max(peak, v) // ④ le pire des pics récents à cette heure
	}
	need := int(peak*(1+margin)/perInstance) + 1
	return max(need, reactive) // ⑤ la réactive reste le filet de sécurité
}
