// Package edge implements the P060 Edge Computing pattern from the book
// The Scaling Edge: redirection by country, refusal of calls without a
// token and the A/B draw happen at the point of presence, without the
// origin.
// Tested companion code: go test -race ./...
package edge

import (
	"hash/fnv"
	"strings"
)

type Request struct {
	Path, Country, Visitor, Token string
}

type Response struct {
	Status   int
	Location string
	Variant  string
	Origin   bool // did the request have to go to the origin?
}

// Handle runs in every point of presence, in a few milliseconds.
func Handle(r Request) Response {
	if r.Path == "/" { // ① local decision, no round trip
		loc := "/fr"
		if r.Country == "CA" {
			loc = "/ca"
		}
		return Response{Status: 302, Location: loc}
	}
	if strings.HasPrefix(r.Path, "/api/") && r.Token == "" {
		return Response{Status: 401} // ② refused before the ocean
	}
	h := fnv.New32a()
	h.Write([]byte(r.Visitor))
	v := "A"
	if h.Sum32()%2 == 1 { // ③ same visitor, same variant, everywhere
		v = "B"
	}
	return Response{Status: 200, Variant: v, Origin: true}
}
