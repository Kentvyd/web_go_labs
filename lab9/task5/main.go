package main

import (
	"flag"
	"fmt"
	"log"
	"sync"

	"lab9/client"
)

const baseURL = "http://localhost:8080"

// runClient выполняет сценарий одного клиента.
func runClient(id int) string {
	c := client.New(baseURL)
	if err := c.Login("user", "user123"); err != nil {
		return fmt.Sprintf("Клиент %d: ошибка входа: %v", id, err)
	}
	log.Printf("[клиент %d] вошёл, токен получен", id)

	created, err := c.Create(client.User{
		Name:  fmt.Sprintf("Client%d", id),
		Email: fmt.Sprintf("client%d@example.com", id),
		Age:   20 + id,
	})
	if err != nil {
		return fmt.Sprintf("Клиент %d: ошибка создания: %v", id, err)
	}
	log.Printf("[клиент %d] создал пользователя id=%d", id, created.ID)

	created.Name += "-updated"
	if _, err := c.Update(created.ID, created); err != nil {
		return fmt.Sprintf("Клиент %d: ошибка обновления: %v", id, err)
	}
	log.Printf("[клиент %d] обновил пользователя id=%d", id, created.ID)

	if _, err := c.Get(created.ID); err != nil {
		return fmt.Sprintf("Клиент %d: ошибка чтения: %v", id, err)
	}
	if _, err := c.List(client.ListQuery{Limit: 5}); err != nil {
		return fmt.Sprintf("Клиент %d: ошибка списка: %v", id, err)
	}
	if err := c.Delete(created.ID); err != nil {
		return fmt.Sprintf("Клиент %d: ошибка удаления: %v", id, err)
	}
	log.Printf("[клиент %d] удалил пользователя id=%d", id, created.ID)

	if err := c.Logout(); err != nil {
		return fmt.Sprintf("Клиент %d: ошибка выхода: %v", id, err)
	}
	return fmt.Sprintf("Клиент %d: все операции выполнены успешно (id=%d)", id, created.ID)
}

// main запускает несколько клиентов одновременно.
func main() {
	n := flag.Int("clients", 5, "сколько клиентов запустить одновременно")
	flag.Parse()
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	results := make([]string, *n)
	var wg sync.WaitGroup

	for i := 1; i <= *n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			results[id-1] = runClient(id)
		}(i)
	}
	wg.Wait()

	fmt.Println("\nИтоги:")
	for _, r := range results {
		fmt.Println(r)
	}
}
