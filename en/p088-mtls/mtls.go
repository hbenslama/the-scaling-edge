// Package mtls implements the P088 Mutual TLS Between Services pattern
// from the book The Scaling Edge: each service presents a certificate
// carrying its SPIFFE identity, and the server only accepts the callers it
// has named.
// Tested companion code: go test -race ./...
package mtls

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"slices"
)

var ErrCaller = errors.New("caller not authorized")

// ServerConfig requires a client certificate signed by the internal
// authority, and an identity on the list of allowed callers.
func ServerConfig(ca *x509.CertPool, cert tls.Certificate,
	allowed []string) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    ca,
		// ① no client certificate, no connection
		ClientAuth: tls.RequireAndVerifyClientCert,
		MinVersion: tls.VersionTLS13,
		VerifyConnection: func(cs tls.ConnectionState) error {
			return authorize(cs.PeerCertificates[0], allowed)
		},
	}
}

// authorize reads the SPIFFE identity of the certificate TLS verified.
func authorize(c *x509.Certificate, allowed []string) error {
	for _, u := range c.URIs {
		if slices.Contains(allowed, u.String()) { // ② identity, not IP
			return nil
		}
	}
	return ErrCaller // ③ valid certificate, but service not allowed
}
