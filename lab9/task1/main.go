package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const baseURL = "http://localhost:8080"

// main запускает меню CRUD-операций.
func main() {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n1. Список  2. Получить по id  3. Создать  4. Обновить  5. Удалить  0. Выход")
		choice := ask(in, "Выберите действие: ")
		switch choice {
		case "1":
			request(http.MethodGet, "/users", nil)
		case "2":
			request(http.MethodGet, "/users/"+ask(in, "id: "), nil)
		case "3":
			if body := askUser(in); body != nil {
				request(http.MethodPost, "/users", body)
			}
		case "4":
			id := ask(in, "id: ")
			if body := askUser(in); body != nil {
				request(http.MethodPut, "/users/"+id, body)
			}
		case "5":
			request(http.MethodDelete, "/users/"+ask(in, "id: "), nil)
		case "0", "":
			return
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

// ask считывает строку после приглашения.
func ask(in *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	in.Scan()
	return strings.TrimSpace(in.Text())
}

// askUser считывает данные пользователя.
func askUser(in *bufio.Scanner) []byte {
	name := ask(in, "Имя: ")
	email := ask(in, "Email: ")
	age, err := strconv.Atoi(ask(in, "Возраст: "))
	if err != nil {
		fmt.Println("Возраст должен быть числом")
		return nil
	}
	body, _ := json.Marshal(map[string]any{"name": name, "email": email, "age": age})
	return body
}

// request отправляет запрос и выводит ответ сервера.
func request(method, path string, body []byte) {
	req, err := http.NewRequest(method, baseURL+path, strings.NewReader(string(body)))
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Не удалось связаться с сервером:", err)
		return
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	fmt.Println("Статус:", resp.Status)
	fmt.Println("Ответ:", strings.TrimSpace(string(data)))
}
