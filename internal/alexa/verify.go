package alexa

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

// https://developer.amazon.com/en-US/docs/alexa/custom-skills/host-a-custom-skill-as-a-web-service.html
func signingURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Hostname(), "s3.amazonaws.com") ||
		(u.Port() != "" && u.Port() != "443") || u.User != nil || u.RawQuery != "" || u.RawPath != "" || strings.ContainsAny(u.Path, "%\\?#") {
		return ""
	}
	name := path.Clean(u.Path)
	if !strings.HasPrefix(name, "/echo.api/") {
		return ""
	}
	return (&url.URL{Scheme: "https", Host: "s3.amazonaws.com", Path: name}).String()
}

type verifier struct {
	mu     sync.Mutex
	url    string
	key    *rsa.PublicKey
	until  time.Time
	client *http.Client
	roots  *x509.CertPool
}

func (v *verifier) authentic(r *http.Request, body []byte) bool {
	name := signingURL(r.Header.Get("SignatureCertChainUrl"))
	signature, err := base64.StdEncoding.DecodeString(r.Header.Get("Signature-256"))
	if name == "" || err != nil || len(signature) == 0 {
		return false
	}
	key := v.signer(r.Context(), name)
	if key == nil {
		return false
	}
	sum := sha256.Sum256(body)
	return rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], signature) == nil
}

func (v *verifier) signer(ctx context.Context, name string) *rsa.PublicKey {
	v.mu.Lock()
	defer v.mu.Unlock()
	if name == v.url && time.Now().Before(v.until) {
		return v.key
	}
	if v.client == nil {
		v.client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", name, nil)
	if err != nil {
		return nil
	}
	res, err := v.client.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 65537))
	if err != nil || len(data) > 65536 {
		return nil
	}
	var leaf *x509.Certificate
	pool := x509.NewCertPool()
	for len(data) > 0 {
		block, rest := pem.Decode(data)
		if block == nil {
			break
		}
		data = rest
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil
		}
		if leaf == nil {
			leaf = cert
		} else {
			pool.AddCert(cert)
		}
	}
	const dns = "echo-api.amazon.com"
	if leaf == nil || !slices.Contains(leaf.DNSNames, dns) {
		return nil
	}
	chains, err := leaf.Verify(x509.VerifyOptions{Roots: v.roots, Intermediates: pool, DNSName: dns, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}})
	if err != nil {
		return nil
	}
	key, ok := leaf.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil
	}
	until := time.Now().Add(time.Hour)
	for _, cert := range chains[0] {
		if cert.NotAfter.Before(until) {
			until = cert.NotAfter
		}
	}
	v.url, v.key, v.until = name, key, until
	return key
}
