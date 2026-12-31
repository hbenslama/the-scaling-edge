package shard

import (
	"context"
	"slices"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P043. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Scatter interroge toutes les partitions en parallèle, fusionne, et nomme celles qui manquent.
func Scatter(ctx context.Context, budget time.Duration, hosts []string,
	query func(ctx context.Context, host string) ([]string, error)) (rows, missing []string) {
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	type part struct {
		host string
		rows []string
		err  error
	}
	ch := make(chan part, len(hosts)) // ① tampon : une partition lente ne bloque aucune goroutine
	for _, h := range hosts {
		go func() {
			r, err := query(ctx, h)
			ch <- part{h, r, err}
		}()
	}
	waiting := slices.Clone(hosts)
	for range hosts {
		select {
		case p := <-ch:
			if p.err == nil {
				rows = append(rows, p.rows...)
				waiting = slices.DeleteFunc(waiting, func(h string) bool { return h == p.host })
			}
		case <-ctx.Done(): // ② délai global : on répond avec ce qu'on a
			slices.Sort(rows)
			return rows, waiting
		}
	}
	slices.Sort(rows)
	return rows, waiting
}

func TestScatterGatherWithASlowShard(t *testing.T) {
	rows, missing := Scatter(context.Background(), 50*time.Millisecond, []string{"db1", "db2", "db3"},
		func(ctx context.Context, h string) ([]string, error) {
			if h == "db2" {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			return []string{h + "-b", h + "-a"}, nil
		})
	if !slices.Equal(rows, []string{"db1-a", "db1-b", "db3-a", "db3-b"}) || !slices.Equal(missing, []string{"db2"}) {
		t.Fatalf("%v %v", rows, missing)
	}
}
