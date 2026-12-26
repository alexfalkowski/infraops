package secrets

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// GeneratePair writes an Ed25519 or RSA key pair, or a self-signed TLS certificate
// and key for dns, to dir. The directory must exist. Existing files are preserved.
func GeneratePair(kind, dns, dir string) error {
	if dir == "" {
		return errors.New("key pair output directory is required")
	}

	switch kind {
	case "ed25519":
		public, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		pub, err := x509.MarshalPKIXPublicKey(public)
		if err != nil {
			return err
		}
		key, err := x509.MarshalPKCS8PrivateKey(private)
		if err != nil {
			return err
		}
		return writePair(dir, "ed25519_public", "ed25519_private",
			pem.Block{Type: "PUBLIC KEY", Bytes: pub}, pem.Block{Type: "PRIVATE KEY", Bytes: key})
	case "rsa":
		key, err := rsa.GenerateKey(rand.Reader, 4096)
		if err != nil {
			return err
		}
		return writePair(dir, "rsa_public", "rsa_private",
			pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&key.PublicKey)},
			pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	case "tls":
		return generateTLS(dns, dir)
	default:
		return errors.New("unsupported key pair")
	}
}

func generateTLS(dns, dir string) error {
	if dns == "" {
		return errors.New("DNS name is required for TLS")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	now := time.Now()
	template := &x509.Certificate{
		Subject:     pkix.Name{CommonName: dns},
		DNSNames:    []string{dns},
		NotBefore:   now,
		NotAfter:    now.Add(3650 * 24 * time.Hour),
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	cert, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return err
	}
	private, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	return writePair(dir, "tls.crt", "tls.key",
		pem.Block{Type: "CERTIFICATE", Bytes: cert}, pem.Block{Type: "PRIVATE KEY", Bytes: private})
}

func writePair(dir, publicName, privateName string, public, private pem.Block) error {
	// filepath.Join would collapse "current/.." before following the symlink.
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}

	path := filepath.Join(resolved, publicName)
	if err := WriteFile(path, pem.EncodeToMemory(&public)); err != nil {
		return err
	}
	if err := WriteFile(filepath.Join(resolved, privateName), pem.EncodeToMemory(&private)); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
