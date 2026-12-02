package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// generateKeyPair создаёт и сохраняет пару ключей RSA.
func generateKeyPair(dir, name string) error {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}
	privDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER})
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	if err := os.WriteFile(filepath.Join(dir, name+"_private.pem"), privPEM, 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+"_public.pem"), pubPEM, 0o644)
}

// readPEM читает содержимое первого блока PEM.
func readPEM(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("в файле нет данных PEM: " + path)
	}
	return block.Bytes, nil
}

// loadPrivateKey загружает закрытый ключ RSA.
func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	der, err := readPEM(path)
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("это не ключ RSA")
	}
	return key, nil
}

// loadPublicKey загружает открытый ключ RSA.
func loadPublicKey(path string) (*rsa.PublicKey, error) {
	der, err := readPEM(path)
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("это не ключ RSA")
	}
	return key, nil
}

// sign подписывает сообщение с помощью RSA-PSS.
func sign(priv *rsa.PrivateKey, message []byte) ([]byte, error) {
	hashed := sha256.Sum256(message)
	return rsa.SignPSS(rand.Reader, priv, crypto.SHA256, hashed[:], nil)
}

// verify проверяет цифровую подпись.
func verify(pub *rsa.PublicKey, message, signature []byte) error {
	hashed := sha256.Sum256(message)
	return rsa.VerifyPSS(pub, crypto.SHA256, hashed[:], signature, nil)
}

// check завершает программу при ошибке.
func check(err error) {
	if err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}
}

// report выводит результат проверки подписи.
func report(err error) {
	if err == nil {
		fmt.Println("  Подпись верна: сообщение подписал владелец ключа и оно не изменялось.")
	} else {
		fmt.Println("  Подпись НЕВЕРНА: сообщение изменено или подписано другим ключом.")
	}
}

// main демонстрирует обмен подписанными сообщениями.
func main() {
	dir := "keys"
	message := "Перевести 100 рублей на счёт Боба"
	if len(os.Args) > 1 {
		message = strings.Join(os.Args[1:], " ")
	}

	fmt.Println("=== Алиса и Мэллори создают пары ключей (файлы в папке keys) ===")
	check(generateKeyPair(dir, "alice"))
	check(generateKeyPair(dir, "mallory"))

	fmt.Println("=== Алиса подписывает сообщение своим закрытым ключом ===")
	alicePriv, err := loadPrivateKey(filepath.Join(dir, "alice_private.pem"))
	check(err)
	signature, err := sign(alicePriv, []byte(message))
	check(err)
	encoded := base64.StdEncoding.EncodeToString(signature)
	check(os.WriteFile(filepath.Join(dir, "message.txt"), []byte(message), 0o644))
	check(os.WriteFile(filepath.Join(dir, "message.sig"), []byte(encoded), 0o644))
	fmt.Printf("  Сообщение: %s\n  Подпись (base64, начало): %s... (%d символов)\n", message, encoded[:32], len(encoded))

	fmt.Println("=== Боб получает файлы и проверяет подпись открытым ключом Алисы ===")
	received, err := os.ReadFile(filepath.Join(dir, "message.txt"))
	check(err)
	receivedSig, err := os.ReadFile(filepath.Join(dir, "message.sig"))
	check(err)
	rawSig, err := base64.StdEncoding.DecodeString(string(receivedSig))
	check(err)
	alicePub, err := loadPublicKey(filepath.Join(dir, "alice_public.pem"))
	check(err)
	report(verify(alicePub, received, rawSig))

	fmt.Println("=== Злоумышленник меняет текст сообщения, подпись оставляет прежней ===")
	report(verify(alicePub, []byte("Перевести 100000 рублей на счёт Мэллори"), rawSig))

	fmt.Println("=== Мэллори подписывает поддельное сообщение своим ключом ===")
	malloryPriv, err := loadPrivateKey(filepath.Join(dir, "mallory_private.pem"))
	check(err)
	fake := []byte("Перевести 100000 рублей на счёт Мэллори")
	fakeSig, err := sign(malloryPriv, fake)
	check(err)
	report(verify(alicePub, fake, fakeSig))
}
