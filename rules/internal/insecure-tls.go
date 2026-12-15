package x

import "crypto/tls"

func bad() *tls.Config {
	// ruleid: internal.insecure-tls
	c := &tls.Config{InsecureSkipVerify: true}
	// ruleid: internal.insecure-tls
	c.InsecureSkipVerify = true
	return c
}

func ok(pool *x509.CertPool) *tls.Config {
	// ok: internal.insecure-tls
	c := &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	// ok: internal.insecure-tls
	c.InsecureSkipVerify = false
	return c
}
