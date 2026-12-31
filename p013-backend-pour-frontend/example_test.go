package bff_test

import (
	"context"
	"encoding/json"
	"fmt"

	bff "github.com/hbenslama/the-scaling-edge/p013-backend-pour-frontend"
)

type scena struct{}

func (scena) Event(context.Context, string) (bff.Event, error) {
	return bff.Event{Title: "Nuit du jazz", Venue: "Olympia, Paris",
		PriceCts: 3950, Description: "… 4 Ko de texte …"}, nil
}
func (scena) SeatsLeft(context.Context, string) (int, error) { return 8, nil }
func (scena) Similar(context.Context, string) ([]string, error) {
	return []string{"e7", "e9"}, nil
}

func Example() {
	c, _ := bff.Card(context.Background(), scena{}, "e42")
	b, _ := json.MarshalIndent(c, "", "  ")
	fmt.Println(string(b))
	// Output:
	// {
	//   "title": "Nuit du jazz",
	//   "subtitle": "Olympia, Paris",
	//   "price": "39,50 €",
	//   "badge": "Plus que 8 places",
	//   "similar": [
	//     "e7",
	//     "e9"
	//   ],
	//   "soldOut": false
	// }
}
