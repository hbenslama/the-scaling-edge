package versioning

// Les ruptures de l'API Scena, de la plus ancienne à la plus récente.
var Changes = []Change{
	{Version: "2026-03-01", Note: "price devient un objet avec devise",
		Down: func(b map[string]any) {
			if p, ok := b["price"].(map[string]any); ok {
				b["price"] = p["amount"] // ③ retour à l'entier en centimes
			}
		}},
	{Version: "2026-09-15", Note: "venue_name renommé venue",
		Down: func(b map[string]any) {
			b["venue_name"] = b["venue"]
			delete(b, "venue")
		}},
}

var Known = []string{"2025-11-01", "2026-03-01", "2026-09-15"}
