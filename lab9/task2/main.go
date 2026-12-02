package main

import (
	"errors"
	"fmt"

	"lab9/client"
)

const baseURL = "http://localhost:8080"

// report форматирует сообщение об ошибке.
func report(err error) {
	var apiErr *client.APIError
	switch {
	case errors.As(err, &apiErr) && apiErr.Status == 404:
		fmt.Println("  Не найдено:", apiErr.Message)
	case errors.As(err, &apiErr):
		fmt.Printf("  Сервер отклонил запрос (код %d): %s\n", apiErr.Status, apiErr.Message)
	default:
		fmt.Println("  Ошибка:", err)
	}
}

// main демонстрирует обработку ответов и ошибок API.
func main() {
	c := client.New(baseURL)

	fmt.Println("1. Создаём пользователя:")
	u, err := c.Create(client.User{Name: "Anna", Email: "anna@example.com", Age: 25})
	if err != nil {
		report(err)
		return
	}
	fmt.Println(" ", client.FormatUser(u))

	fmt.Println("2. Список пользователей:")
	list, err := c.List(client.ListQuery{})
	if err != nil {
		report(err)
	} else {
		fmt.Println(client.FormatList(list))
	}

	fmt.Println("3. Обновляем пользователя:")
	u.Name = "Anna Petrova"
	updated, err := c.Update(u.ID, u)
	if err != nil {
		report(err)
	} else {
		fmt.Println(" ", client.FormatUser(updated))
	}

	fmt.Println("4. Ищем пользователя, которого нет:")
	if _, err := c.Get(99999); err != nil {
		report(err)
	}

	fmt.Println("5. Создаём пользователя с неверным email:")
	if _, err := c.Create(client.User{Name: "Ivan", Email: "not-an-email", Age: 20}); err != nil {
		report(err)
	}

	fmt.Println("6. Удаляем созданного пользователя:")
	if err := c.Delete(u.ID); err != nil {
		report(err)
	} else {
		fmt.Println("  Удалено, id =", u.ID)
	}

	fmt.Println("7. Обращаемся к серверу, которого нет:")
	if _, err := client.New("http://localhost:1").List(client.ListQuery{}); err != nil {
		report(err)
	}
}
