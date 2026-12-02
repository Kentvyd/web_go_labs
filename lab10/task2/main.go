package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// newGCM создаёт шифр AES-GCM с ключом из пароля.
func newGCM(passphrase string) (cipher.AEAD, error) {
	key := sha256.Sum256([]byte(passphrase))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// encrypt шифрует строку и кодирует результат в base64.
func encrypt(plaintext, passphrase string) (string, error) {
	gcm, err := newGCM(passphrase)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// decrypt расшифровывает данные и проверяет их целостность.
func decrypt(encoded, passphrase string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return "", errors.New("шифртекст не похож на base64")
	}
	gcm, err := newGCM(passphrase)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("шифртекст слишком короткий")
	}
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("не удалось расшифровать: неверный ключ или данные повреждены")
	}
	return string(plaintext), nil
}

// ask считывает строку после приглашения.
func ask(in *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	in.Scan()
	return strings.TrimSpace(in.Text())
}

// main запускает меню шифрования и расшифрования.
func main() {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n1. Зашифровать\n2. Расшифровать\n0. Выход")
		switch ask(in, "Выберите действие: ") {
		case "1":
			text := ask(in, "Строка: ")
			key := ask(in, "Секретный ключ: ")
			result, err := encrypt(text, key)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			fmt.Println("Шифртекст (base64):", result)
		case "2":
			encoded := ask(in, "Шифртекст (base64): ")
			key := ask(in, "Секретный ключ: ")
			result, err := decrypt(encoded, key)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			fmt.Println("Расшифровано:", result)
		case "0", "":
			return
		default:
			fmt.Println("Неизвестная команда.")
		}
	}
}
