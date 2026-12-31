// Package olap implémente le pattern P049 Séparer transactionnel et
// analytique du livre The Scaling Edge : les commandes sont écrites ligne
// par ligne, puis copiées en colonnes pour les analyses.
// Code compagnon testé : go test -race ./...
package olap

// Order : une ligne transactionnelle, lue et écrite en entier.
type Order struct {
	ID        string
	Buyer     string
	Email     string
	EventID   string
	City      string
	Seats     int
	AmountCts int64
	Status    string
}

// Columns : la même donnée, rangée colonne par colonne.
type Columns struct {
	City      []string
	AmountCts []int64
	Status    []string
}

// Load est le travail de copie (ETL, ou flux de modifications).
func Load(rows []Order) Columns {
	c := Columns{
		City:      make([]string, 0, len(rows)),
		AmountCts: make([]int64, 0, len(rows)),
		Status:    make([]string, 0, len(rows)),
	}
	for _, r := range rows {
		c.City = append(c.City, r.City) // ① une colonne par champ analysé
		c.AmountCts = append(c.AmountCts, r.AmountCts)
		c.Status = append(c.Status, r.Status)
	}
	return c
}

// RevenueByCity ne lit que trois colonnes, jamais les données personnelles.
func (c Columns) RevenueByCity() (map[string]int64, int) {
	out := map[string]int64{}
	for i := range c.City { // ② parcours séquentiel, sans index
		if c.Status[i] == "paid" {
			out[c.City[i]] += c.AmountCts[i]
		}
	}
	return out, 3 // ③ colonnes lues, sur 8
}
