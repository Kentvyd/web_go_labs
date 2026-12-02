package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// serial создаёт случайный серийный номер сертификата.
func serial() *big.Int {
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	if err != nil {
		panic(err)
	}
	return n
}

// issue выпускает сертификат и создаёт его ключ.
func issue(tmpl, parent *x509.Certificate, parentKey *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	if parent == nil {
		parent, parentKey = tmpl, key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, parentKey)
	if err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	return cert, key, err
}

// writePEM записывает данные в формате PEM.
func writePEM(path, blockType string, der []byte, mode os.FileMode) error {
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der}), mode)
}

// saveCert сохраняет сертификат и закрытый ключ.
func saveCert(dir, name string, cert *x509.Certificate, key *ecdsa.PrivateKey) error {
	if err := writePEM(filepath.Join(dir, name+".pem"), "CERTIFICATE", cert.Raw, 0o644); err != nil {
		return err
	}
	if key == nil {
		return nil
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	return writePEM(filepath.Join(dir, name+".key"), "EC PRIVATE KEY", keyDER, 0o600)
}

// main создаёт сертификаты для взаимной TLS-аутентификации.
func main() {
	dir := "certs"
	if err := os.MkdirAll(dir, 0o700); err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}
	now := time.Now()
	notBefore, notAfter := now.Add(-time.Hour), now.AddDate(1, 0, 0)

	caCert, caKey, err := issue(&x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "Lab10 Test CA", Organization: []string{"Lab10"}},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}, nil, nil)
	if err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}

	serverCert, serverKey, err := issue(&x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: "localhost", Organization: []string{"Lab10"}},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}, caCert, caKey)
	if err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}

	clientCert, clientKey, err := issue(&x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: "lab10-client", Organization: []string{"Lab10"}},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, caCert, caKey)
	if err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}

	for _, item := range []struct {
		name string
		cert *x509.Certificate
		key  *ecdsa.PrivateKey
	}{{"ca", caCert, nil}, {"server", serverCert, serverKey}, {"client", clientCert, clientKey}} {
		if err := saveCert(dir, item.name, item.cert, item.key); err != nil {
			fmt.Println("Ошибка:", err)
			os.Exit(1)
		}
	}
	fmt.Println("Сертификаты созданы в папке certs: ca.pem, server.pem, server.key, client.pem, client.key")
	fmt.Println("Корневой сертификат подписал серверный и клиентский; его закрытый ключ не сохраняется.")
}
