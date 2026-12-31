// Package cdc implements the P036 Change Data Capture pattern from the
// book The Scaling Edge: a connector reads the database log, resumes from
// its last position and publishes every change, without touching the
// application.
// Tested companion code: go test -race ./...
package cdc

// Change: one line of the transaction log (WAL, binlog).
type Change struct {
	LSN   int64 // position in the log, increasing
	Table string
	Op    string // "c" create, "u" update, "d" delete
	Key   string
	After map[string]any // state after the change, nil if "d"
}

// Connector follows some of the tables and keeps its position.
type Connector struct {
	Tables map[string]bool
	Offset int64 // last LSN published successfully
}

// Poll publishes changes after Offset, in log order, and moves Offset
// forward after each successful publish.
func (c *Connector) Poll(log []Change, publish func(Change) error) error {
	for _, ch := range log {
		if ch.LSN <= c.Offset {
			continue // ① already published on a previous pass
		}
		if c.Tables[ch.Table] {
			if err := publish(ch); err != nil {
				return err // ② resume exactly here
			}
		}
		c.Offset = ch.LSN // ③ position saved after success
	}
	return nil
}

// Snapshot publishes a table's initial state, then sets the starting
// position to the LSN read before the copy: nothing is lost in between.
func (c *Connector) Snapshot(rows []Change, startLSN int64,
	publish func(Change) error) error {
	for _, r := range rows {
		r.Op = "r" // ④ initial read, distinct from a create
		if err := publish(r); err != nil {
			return err
		}
	}
	c.Offset = startLSN
	return nil
}
