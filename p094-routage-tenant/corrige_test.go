package routing

import (
	"slices"
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P094. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Domains associe un domaine personnalisé vérifié à un client, puis suit la voie normale.
type Domains struct {
	Dir      *Directory
	Base     string            // scena.app
	verified map[string]string // domaine -> client
}

// Verify n'enregistre un domaine que si son propriétaire a publié notre jeton en DNS.
func (d *Domains) Verify(domain, tenant, token string, txt func(string) []string) bool {
	if !slices.Contains(txt("_scena."+domain), token) {
		return false
	}
	d.verified[strings.ToLower(domain)] = tenant
	return true
}

func (d *Domains) Resolve(host string) (Placement, error) {
	host = strings.ToLower(host)
	if strings.HasSuffix(host, "."+d.Base) {
		return d.Dir.Resolve(host)
	}
	tenant, ok := d.verified[host] // table exacte : jamais le premier mot d'un domaine inconnu
	if !ok {
		return Placement{}, ErrUnknown
	}
	return d.Dir.Resolve(tenant + "." + d.Base)
}

func TestCustomDomains(t *testing.T) {
	dir := &Directory{}
	dir.Set(Placement{Tenant: "lyon", Region: "eu", Target: "cell-2"})
	d := &Domains{Dir: dir, Base: "scena.app", verified: map[string]string{}}
	dns := func(name string) []string {
		if name == "_scena.billets.opera.example" {
			return []string{"tok-lyon"}
		}
		return nil
	}
	if d.Verify("lyon.attacker.example", "lyon", "tok-x", dns) {
		t.Fatal("domaine non prouvé")
	}
	if !d.Verify("Billets.Opera.example", "lyon", "tok-lyon", func(n string) []string { return dns(strings.ToLower(n)) }) {
		t.Fatal("domaine prouvé")
	}
	for host, ok := range map[string]bool{"billets.opera.example": true, "lyon.scena.app": true, "lyon.attacker.example": false} {
		if p, err := d.Resolve(host); (err == nil) != ok || ok && p.Target != "cell-2" {
			t.Errorf("%s: %+v %v", host, p, err)
		}
	}
}
