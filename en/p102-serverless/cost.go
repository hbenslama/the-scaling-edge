// Package serverless implements the P102 Serverless Functions pattern from
// the book The Scaling Edge: you pay per request and per millisecond; the
// calculation tells from which volume a permanent server becomes cheaper.
// Tested companion code: go test -race ./...
package serverless

// Prices: assumptions to replace with the price list of the provider and
// region (orders of magnitude for an x86 function in 2026).
type Prices struct {
	PerMillionRequests float64 // en dollars
	PerGBSecond        float64
	ServerPerMonth     float64 // one permanent instance
	ServersForHA       int     // at least two, in two zones
}

// Monthly compares the two models for one month of traffic.
func Monthly(p Prices, requests, avgMs, memGB float64) (fn, srv float64) {
	gbSeconds := requests * avgMs / 1000 * memGB // ① duration × memory
	fn = requests/1e6*p.PerMillionRequests + gbSeconds*p.PerGBSecond
	srv = p.ServerPerMonth * float64(p.ServersForHA) // ② paid even when idle
	return fn, srv
}

// BreakEven: the monthly volume beyond which the server wins.
func BreakEven(p Prices, avgMs, memGB float64) float64 {
	perReq := p.PerMillionRequests/1e6 + avgMs/1000*memGB*p.PerGBSecond
	return p.ServerPerMonth * float64(p.ServersForHA) / perReq // ③
}
