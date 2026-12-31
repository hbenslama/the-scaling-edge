// Package cdc implémente le pattern P036 Capture des changements de
// données du livre The Scaling Edge : un connecteur lit le journal de la
// base, reprend à sa dernière position et publie chaque changement,
// sans toucher à l'application. Code compagnon testé : go test -race ./...
package cdc

// Change : une ligne du journal de transactions (WAL, binlog).
type Change struct {
	LSN   int64 // position dans le journal, croissante
	Table string
	Op    string // "c" création, "u" mise à jour, "d" suppression
	Key   string
	After map[string]any // état après le changement, nil si "d"
}

// Connector suit une partie des tables et retient sa position.
type Connector struct {
	Tables map[string]bool
	Offset int64 // dernier LSN publié avec succès
}

// Poll publie les changements postérieurs à Offset, dans l'ordre du
// journal, et avance Offset après chaque publication réussie.
func (c *Connector) Poll(log []Change, publish func(Change) error) error {
	for _, ch := range log {
		if ch.LSN <= c.Offset {
			continue // ① déjà publié lors d'un passage précédent
		}
		if c.Tables[ch.Table] {
			if err := publish(ch); err != nil {
				return err // ② on reprendra exactement ici
			}
		}
		c.Offset = ch.LSN // ③ position enregistrée après succès
	}
	return nil
}

// Snapshot publie l'état initial d'une table, puis fixe la position de
// départ au LSN lu avant la copie : rien n'est perdu entre les deux.
func (c *Connector) Snapshot(rows []Change, startLSN int64,
	publish func(Change) error) error {
	for _, r := range rows {
		r.Op = "r" // ④ lecture initiale, distincte d'une création
		if err := publish(r); err != nil {
			return err
		}
	}
	c.Offset = startLSN
	return nil
}
