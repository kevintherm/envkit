package ca

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/paths"
	"github.com/kevintherm/devkit/infra/state"
)

type Authority struct{ Paths paths.Layout }

func (a Authority) Init(ctx context.Context) (string, error) {
	return a.update(ctx, nil)
}

func (a Authority) Issue(ctx context.Context, site domain.Site) (string, error) {
	if err := site.Validate(); err != nil {
		return "", err
	}
	return a.update(ctx, &site)
}

func (a Authority) update(ctx context.Context, site *domain.Site) (string, error) {
	root, err := a.Paths.Open(ctx, true)
	if err != nil {
		return "", err
	}
	defer root.Close()
	dirName := filepath.Base(a.Paths.CA())
	if err := root.Mkdir(dirName, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	info, err := root.Lstat(dirName)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return "", fmt.Errorf("unsafe CA directory %s", a.Paths.CA())
	}
	dir, err := root.OpenRoot(dirName)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	lock, err := state.Lock(ctx, dir, "lock")
	if err != nil {
		return "", err
	}
	defer lock.Close()
	now := time.Now()
	cert, key, err := a.rootPair(ctx, dir, now)
	if err != nil {
		return "", err
	}
	rootPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
	if err := state.Replace(ctx, dir, filepath.Base(a.Paths.RootCA()), rootPEM); err != nil {
		return "", err
	}
	if site == nil {
		return a.Paths.RootCA(), nil
	}
	names := slices.Compact(append([]string{site.Domain}, site.Aliases...))
	path := a.Paths.SiteCertificate(site.Domain)
	name := filepath.Base(path)
	existing, _, err := readPair(dir, name)
	if err == nil && existing.CheckSignatureFrom(cert) == nil &&
		slices.Equal(existing.DNSNames, names) && now.AddDate(0, 0, 7).Before(existing.NotAfter) {
		return path, nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	tmpl := &x509.Certificate{
		Subject: pkix.Name{CommonName: site.Domain}, DNSNames: names,
		NotBefore: now.Add(-time.Minute), NotAfter: minTime(now.AddDate(0, 3, 0), cert.NotAfter),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	_, _, err = createPair(ctx, dir, name, tmpl, cert, key)
	return path, err
}

func (a Authority) rootPair(ctx context.Context, dir *os.Root, now time.Time) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	name := filepath.Base(a.Paths.RootCAPair())
	cert, key, err := readPair(dir, name)
	if err == nil {
		if !cert.IsCA || cert.CheckSignatureFrom(cert) != nil || !now.Before(cert.NotAfter) {
			return nil, nil, fmt.Errorf("devkit root CA is invalid or expired")
		}
		return cert, key, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}
	tmpl := &x509.Certificate{
		Subject:   pkix.Name{CommonName: "DevKit Local Root CA"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(5, 0, 0),
		BasicConstraintsValid: true, IsCA: true, MaxPathLenZero: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	return createPair(ctx, dir, name, tmpl, tmpl, nil)
}

func readPair(dir *os.Root, name string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	info, err := dir.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, nil, fmt.Errorf("unsafe private key file %s", name)
	}
	data, err := dir.ReadFile(name)
	if err != nil {
		return nil, nil, err
	}
	first, rest := pem.Decode(data)
	second, _ := pem.Decode(rest)
	if first == nil || first.Type != "CERTIFICATE" || second == nil || second.Type != "EC PRIVATE KEY" {
		return nil, nil, fmt.Errorf("invalid certificate/key pair %s", name)
	}
	cert, err := x509.ParseCertificate(first.Bytes)
	if err != nil {
		return nil, nil, err
	}
	key, err := x509.ParseECPrivateKey(second.Bytes)
	if err != nil || !key.PublicKey.Equal(cert.PublicKey) {
		return nil, nil, fmt.Errorf("invalid or mismatched private key %s", name)
	}
	return cert, key, nil
}

func createPair(ctx context.Context, dir *os.Root, name string, tmpl, parent *x509.Certificate, signer *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	if signer == nil {
		signer = key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
	if err != nil {
		return nil, nil, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	err = state.Replace(ctx, dir, name, append(certPEM, keyPEM...))
	return cert, key, err
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
