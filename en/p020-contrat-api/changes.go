package versioning

// The breaking changes of the Scena API, oldest to newest.
var Changes = []Change{
	{Version: "2026-03-01", Note: "price becomes an object with currency",
		Down: func(b map[string]any) {
			if p, ok := b["price"].(map[string]any); ok {
				b["price"] = p["amount"] // ③ back to an integer in cents
			}
		}},
	{Version: "2026-09-15", Note: "venue_name renamed venue",
		Down: func(b map[string]any) {
			b["venue_name"] = b["venue"]
			delete(b, "venue")
		}},
}

var Known = []string{"2025-11-01", "2026-03-01", "2026-09-15"}
