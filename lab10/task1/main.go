package main

import (
	"bufio"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"strings"
)

var algorithms = map[string]func() hash.Hash{
	"md5":    md5.New,
	"sha256": sha256.New,
	"sha512": sha512.New,
}

// computeHash вычисляет хэш строки выбранным алгоритмом.
func computeHash(algo, text string) (string, error) {
	newHash, ok := algorithms[algo]
	if !ok {
		return "", fmt.Errorf("неизвестный алгоритм %q (доступны: md5, sha256, sha512)", algo)
	}
	h := newHash()
	h.Write([]byte(text))
	return hex.EncodeToString(h.Sum(nil)), nil
}

// verifyHash проверяет соответствие строки заданному хэшу.
func verifyHash(algo, text, expected string) (bool, error) {
	actual, err := computeHash(algo, text)
	if err != nil {
		return false, err
	}
	expected = strings.ToLower(strings.TrimSpace(expected))
	return subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1, nil
}

// ask считывает строку после приглашения.
func ask(in *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	in.Scan()
	return strings.TrimSpace(in.Text())
}

// chooseAlgo запрашивает алгоритм хэширования.
func chooseAlgo(in *bufio.Scanner) string {
	algo := strings.ToLower(ask(in, "Алгоритм (md5, sha256, sha512; Enter — sha256): "))
	if algo == "" {
		return "sha256"
	}
	return algo
}

// main запускает меню хэширования и проверки целостности.
func main() {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n1. Вычислить хэш строки\n2. Проверить целостность (строка и её хэш)\n0. Выход")
		switch ask(in, "Выберите действие: ") {
		case "1":
			text := ask(in, "Строка: ")
			algo := chooseAlgo(in)
			sum, err := computeHash(algo, text)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			fmt.Printf("%s: %s\n", strings.ToUpper(algo), sum)
		case "2":
			text := ask(in, "Строка: ")
			algo := chooseAlgo(in)
			expected := ask(in, "Хэш для сравнения: ")
			ok, err := verifyHash(algo, text, expected)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			if ok {
				fmt.Println("Данные не изменены: хэш совпадает.")
			} else {
				fmt.Println("ВНИМАНИЕ: хэш не совпадает — данные изменены или хэш введён неверно.")
			}
		case "0", "":
			return
		default:
			fmt.Println("Неизвестная команда.")
		}
	}
}
