// Package audit implémente le pattern P090 Journal d'audit immuable du
// livre The Scaling Edge : chaque entrée contient l'empreinte de la
// précédente ; modifier ou retirer une ligne casse toute la suite.
// Code compagnon testé : go test -race ./...
package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Entry struct {
	Seq    int
	Actor  string
	Action string
	Prev   string // empreinte de l'entrée précédente
	Hash   string
}

func digest(e Entry) string {
	s := fmt.Sprintf("%d|%s|%s|%s", e.Seq, e.Actor, e.Action, e.Prev)
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type Log struct {
	Entries []Entry
}

// Append ajoute seulement à la fin ; aucune méthode ne modifie.
func (l *Log) Append(actor, action string) Entry {
	prev := "genese"
	if n := len(l.Entries); n > 0 {
		prev = l.Entries[n-1].Hash // ① chaînée à la précédente
	}
	e := Entry{Seq: len(l.Entries), Actor: actor, Action: action, Prev: prev}
	e.Hash = digest(e)
	l.Entries = append(l.Entries, e)
	return e
}

// Verify renvoie l'indice de la première entrée altérée, ou -1.
func (l *Log) Verify() int {
	prev := "genese"
	for i, e := range l.Entries {
		if e.Prev != prev || digest(e) != e.Hash || e.Seq != i {
			return i // ② une retouche casse la chaîne à cet endroit
		}
		prev = e.Hash
	}
	return -1
}

// Head est publiée ailleurs (stockage WORM) : la retoucher ne suffit plus.
func (l *Log) Head() string {
	if len(l.Entries) == 0 {
		return ""
	}
	return l.Entries[len(l.Entries)-1].Hash // ③ ancre externe
}
