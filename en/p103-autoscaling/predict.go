package autoscaling

// Forecast prepares capacity for an hour from past weeks at the same
// hour, with a margin, and a floor given by the reactive loop.
func Forecast(sameHourPastWeeks []float64, perInstance, margin float64,
	reactive int) int {
	peak := 0.0
	for _, v := range sameHourPastWeeks {
		peak = max(peak, v) // ④ the worst recent peak at this hour
	}
	need := int(peak*(1+margin)/perInstance) + 1
	return max(need, reactive) // ⑤ the reactive loop stays the safety net
}
