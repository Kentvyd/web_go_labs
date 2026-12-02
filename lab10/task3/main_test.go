package main

import (
	"path/filepath"
	"testing"
)

// TestKeyFilesAndSignature проверяет сохранение ключей, подпись и её проверку.
func TestKeyFilesAndSignature(t *testing.T) {
	dir := t.TempDir()
	if err := generateKeyPair(dir, "alice"); err != nil {
		t.Fatal(err)
	}
	priv, err := loadPrivateKey(filepath.Join(dir, "alice_private.pem"))
	if err != nil {
		t.Fatal(err)
	}
	pub, err := loadPublicKey(filepath.Join(dir, "alice_public.pem"))
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("Перевести 100 рублей")
	sig, err := sign(priv, message)
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(pub, message, sig); err != nil {
		t.Errorf("верная подпись отклонена: %v", err)
	}
	if err := verify(pub, []byte("Перевести 100000 рублей"), sig); err == nil {
		t.Error("подпись под изменённым сообщением не должна быть верной")
	}
}

// TestSignatureFromAnotherKey проверяет отказ при подписи другим ключом.
func TestSignatureFromAnotherKey(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"alice", "mallory"} {
		if err := generateKeyPair(dir, name); err != nil {
			t.Fatal(err)
		}
	}
	malloryPriv, _ := loadPrivateKey(filepath.Join(dir, "mallory_private.pem"))
	alicePub, _ := loadPublicKey(filepath.Join(dir, "alice_public.pem"))

	message := []byte("сообщение")
	sig, err := sign(malloryPriv, message)
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(alicePub, message, sig); err == nil {
		t.Error("подпись Мэллори не должна проходить проверку ключом Алисы")
	}
}

// TestSignatureIsRandomized проверяет случайность подписей RSA-PSS.
func TestSignatureIsRandomized(t *testing.T) {
	dir := t.TempDir()
	if err := generateKeyPair(dir, "alice"); err != nil {
		t.Fatal(err)
	}
	priv, _ := loadPrivateKey(filepath.Join(dir, "alice_private.pem"))
	pub, _ := loadPublicKey(filepath.Join(dir, "alice_public.pem"))

	msg := []byte("одно и то же")
	s1, _ := sign(priv, msg)
	s2, _ := sign(priv, msg)
	if string(s1) == string(s2) {
		t.Error("подписи PSS должны отличаться из-за случайной соли")
	}
	if verify(pub, msg, s1) != nil || verify(pub, msg, s2) != nil {
		t.Error("обе подписи должны быть верными")
	}
}

// TestLoadErrors проверяет ошибки при загрузке ключей.
func TestLoadErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := loadPrivateKey(filepath.Join(dir, "нет_такого.pem")); err == nil {
		t.Error("ожидалась ошибка для несуществующего файла")
	}
	if err := generateKeyPair(dir, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPublicKey(filepath.Join(dir, "alice_private.pem")); err == nil {
		t.Error("ожидалась ошибка при загрузке закрытого ключа как открытого")
	}
}
