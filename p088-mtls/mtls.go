// Package mtls implémente le pattern P088 Authentification mutuelle entre
// services du livre The Scaling Edge : chaque service présente un
// certificat portant son identité SPIFFE, et le serveur n'accepte que les
// appelants qu'il a nommés.
// Code compagnon testé : go test -race ./...
package mtls

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"slices"
)

var ErrCaller = errors.New("appelant non autorisé")

// ServerConfig exige un certificat client signé par l'autorité interne,
// et une identité figurant dans la liste des appelants permis.
func ServerConfig(ca *x509.CertPool, cert tls.Certificate,
	allowed []string) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    ca,
		// ① pas de certificat client, pas de connexion
		ClientAuth: tls.RequireAndVerifyClientCert,
		MinVersion: tls.VersionTLS13,
		VerifyConnection: func(cs tls.ConnectionState) error {
			return authorize(cs.PeerCertificates[0], allowed)
		},
	}
}

// authorize lit l'identité SPIFFE du certificat, déjà vérifié par TLS.
func authorize(c *x509.Certificate, allowed []string) error {
	for _, u := range c.URIs {
		if slices.Contains(allowed, u.String()) { // ② l'identité, pas l'IP
			return nil
		}
	}
	return ErrCaller // ③ certificat valide, mais service non permis
}
