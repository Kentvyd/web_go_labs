package main

import (
	"encoding/base64"
	"testing"
)

// TestEncryptDecryptRoundTrip проверяет восстановление исходного текста.
func TestEncryptDecryptRoundTrip(t *testing.T) {
	for _, text := range []string{"hello", "", "Секретное сообщение: 12345!", "строка\nиз двух строк"} {
		encrypted, err := encrypt(text, "my-secret")
		if err != nil {
			t.Fatal(err)
		}
		got, err := decrypt(encrypted, "my-secret")
		if err != nil || got != text {
			t.Errorf("расшифровано %q, %v; ожидалось %q", got, err, text)
		}
	}
}

// TestWrongKey проверяет отказ при неверном ключе.
func TestWrongKey(t *testing.T) {
	encrypted, _ := encrypt("secret", "right-key")
	if got, err := decrypt(encrypted, "wrong-key"); err == nil {
		t.Errorf("с неверным ключом получено %q вместо ошибки", got)
	}
}

// TestTamperedCiphertext проверяет обнаружение изменения шифртекста.
func TestTamperedCiphertext(t *testing.T) {
	encrypted, _ := encrypt("secret", "key")
	raw, _ := base64.StdEncoding.DecodeString(encrypted)
	raw[len(raw)-1] ^= 0x01
	forged := base64.StdEncoding.EncodeToString(raw)
	if _, err := decrypt(forged, "key"); err == nil {
		t.Error("изменённый шифртекст должен быть отклонён")
	}
}

// TestEncryptionIsRandomized проверяет различие результатов повторного шифрования.
func TestEncryptionIsRandomized(t *testing.T) {
	a, _ := encrypt("same", "key")
	b, _ := encrypt("same", "key")
	if a == b {
		t.Error("два шифрования одной строки дали одинаковый результат")
	}
}

// TestBadInput проверяет обработку некорректных данных.
func TestBadInput(t *testing.T) {
	if _, err := decrypt("это не base64!!!", "key"); err == nil {
		t.Error("ожидалась ошибка для не-base64")
	}
	if _, err := decrypt("AAAA", "key"); err == nil {
		t.Error("ожидалась ошибка для слишком короткого шифртекста")
	}
}
