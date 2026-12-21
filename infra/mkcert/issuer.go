// Package mkcert issues site certificates with the user's mkcert binary.
package mkcert

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/state"
)

type Issuer struct{ Paths paths.Layout }

// Root returns mkcert's CAROOT. mkcert creates its root CA there on first
// use; that directory belongs to mkcert, not to envkit.
func (i Issuer) Root(ctx context.Context, bin string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "-CAROOT").Output()
	if err != nil {
		return "", fmt.Errorf("mkcert -CAROOT: %w", err)
	}
	root := strings.TrimSpace(string(out))
	if !filepath.IsAbs(root) {
		return "", fmt.Errorf("mkcert reported a relative CAROOT %q", root)
	}
	return root, nil
}

func (i Issuer) Issue(ctx context.Context, bin string, site domain.Site) (string, error) {
	if err := site.Validate(); err != nil {
		return "", err
	}
	names := slices.Compact(append([]string{site.Domain}, site.Aliases...))
	root, err := i.Root(ctx, bin)
	if err != nil {
		return "", err
	}
	authority, err := readCertificate(filepath.Join(root, "rootCA.pem"))
	if err != nil {
		authority = nil // mkcert creates the root during the first issue.
	}
	target := i.Paths.MkcertCertificate(site.Domain)
	if current(target, authority, names) {
		return target, nil
	}
	stateDir, err := i.Paths.Open(ctx, true)
	if err != nil {
		return "", err
	}
	defer stateDir.Close()
	rel, err := filepath.Rel(i.Paths.Root, i.Paths.Mkcert())
	if err != nil {
		return "", err
	}
	if err := stateDir.MkdirAll(rel, 0700); err != nil {
		return "", err
	}
	dir, err := stateDir.OpenRoot(rel)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	pair, err := run(ctx, bin, i.Paths.Mkcert(), names)
	if err != nil {
		return "", err
	}
	return target, state.Replace(ctx, dir, filepath.Base(target), pair)
}

// run issues into a private temp directory and returns the verified pair as
// one PEM, so a failed run never replaces a working certificate.
func run(ctx context.Context, bin, parent string, names []string) ([]byte, error) {
	tmp, err := os.MkdirTemp(parent, ".issue-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	certFile, keyFile := filepath.Join(tmp, "cert.pem"), filepath.Join(tmp, "key.pem")
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	args := append([]string{"-cert-file", certFile, "-key-file", keyFile, "--"}, names...)
	if out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("mkcert: %w: %s", err, strings.TrimSpace(string(out)))
	}
	certPEM, err := os.ReadFile(certFile)
	if err != nil {
		return nil, err
	}
	keyPEM, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, err
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("mkcert produced a mismatched pair: %w", err)
	}
	if !covers(pair.Leaf, names) {
		return nil, fmt.Errorf("mkcert certificate does not cover %v", names)
	}
	return append(certPEM, keyPEM...), nil
}

func current(path string, authority *x509.Certificate, names []string) bool {
	leaf, err := readCertificate(path)
	return err == nil && authority != nil && leaf.CheckSignatureFrom(authority) == nil &&
		covers(leaf, names) && time.Now().AddDate(0, 0, 7).Before(leaf.NotAfter)
}

func covers(cert *x509.Certificate, names []string) bool {
	for _, name := range names {
		if !slices.Contains(cert.DNSNames, name) {
			return false
		}
	}
	return true
}

func readCertificate(path string) (*x509.Certificate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("no certificate in %s", path)
	}
	return x509.ParseCertificate(block.Bytes)
}
