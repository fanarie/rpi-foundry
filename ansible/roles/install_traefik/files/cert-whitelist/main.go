package cert_whitelist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
)

type Config struct {
	AllowedFingerprints []string `json:"allowedFingerprints,omitempty" yaml:"allowedFingerprints,omitempty"`
}

func CreateConfig() *Config {
	return &Config{
		AllowedFingerprints: []string{},
	}
}

type CertWhitelist struct {
	next   http.Handler
	config *Config
	name   string
}

func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}
	return &CertWhitelist{
		next:   next,
		config: config,
		name:   name,
	}, nil
}

func (m *CertWhitelist) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	if req.TLS == nil || len(req.TLS.PeerCertificates) == 0 {
		http.Error(rw, "Forbidden: No client certificate provided", http.StatusForbidden)
		return
	}

	cert := req.TLS.PeerCertificates[0]
	hash := sha256.Sum256(cert.Raw)
	fingerprint := hex.EncodeToString(hash[:])

	authorized := false
	for _, allowed := range m.config.AllowedFingerprints {
		if fingerprint == allowed {
			authorized = true
			break
		}
	}

	if !authorized {
		http.Error(rw, "Forbidden: Unknown client certificate", http.StatusForbidden)
		return
	}

	m.next.ServeHTTP(rw, req)
}
