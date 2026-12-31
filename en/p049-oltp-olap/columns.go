// Package olap implements the P049 Separating OLTP and OLAP pattern from
// the book The Scaling Edge: orders are written row by row, then copied
// into columns for analytics.
// Tested companion code: go test -race ./...
package olap

// Order: a transactional row, read and written as a whole.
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

// Columns: the same data, stored column by column.
type Columns struct {
	City      []string
	AmountCts []int64
	Status    []string
}

// Load is the copy job (ETL, or a change data stream).
func Load(rows []Order) Columns {
	c := Columns{
		City:      make([]string, 0, len(rows)),
		AmountCts: make([]int64, 0, len(rows)),
		Status:    make([]string, 0, len(rows)),
	}
	for _, r := range rows {
		c.City = append(c.City, r.City) // ① one column per analyzed field
		c.AmountCts = append(c.AmountCts, r.AmountCts)
		c.Status = append(c.Status, r.Status)
	}
	return c
}

// RevenueByCity reads only three columns, never the personal data.
func (c Columns) RevenueByCity() (map[string]int64, int) {
	out := map[string]int64{}
	for i := range c.City { // ② sequential scan, no index
		if c.Status[i] == "paid" {
			out[c.City[i]] += c.AmountCts[i]
		}
	}
	return out, 3 // ③ columns read, out of 8
}
