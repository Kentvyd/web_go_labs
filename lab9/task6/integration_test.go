package task6

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"lab9/api"
	"lab9/client"
	"lab9/ui"
)

// newServer создаёт тестовый сервер с временной базой.
func newServer(t *testing.T, requireAuth bool) *httptest.Server {
	t.Helper()
	store, err := api.NewSQLStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	srv := httptest.NewServer(api.NewHandler(store, requireAuth))
	t.Cleanup(srv.Close)
	return srv
}

// newUser создаёт тестового пользователя.
func newUser(i int) client.User {
	return client.User{Name: fmt.Sprintf("User%d", i), Email: fmt.Sprintf("user%d@example.com", i), Age: 20 + i}
}

// TestCRUDWithoutAuth проверяет CRUD-операции без авторизации.
func TestCRUDWithoutAuth(t *testing.T) {
	srv := newServer(t, false)
	c := client.New(srv.URL)

	created, err := c.Create(newUser(1))
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Name != "User1" {
		t.Errorf("создан неожиданный пользователь: %+v", created)
	}

	got, err := c.Get(created.ID)
	if err != nil || got != created {
		t.Errorf("Get: %+v, %v", got, err)
	}

	created.Name = "Renamed"
	updated, err := c.Update(created.ID, created)
	if err != nil || updated.Name != "Renamed" {
		t.Errorf("Update: %+v, %v", updated, err)
	}

	list, err := c.List(client.ListQuery{})
	if err != nil || list.Total != 1 || list.Data[0].Name != "Renamed" {
		t.Errorf("List: %+v, %v", list, err)
	}

	if err := c.Delete(created.ID); err != nil {
		t.Errorf("Delete: %v", err)
	}
	if _, err := c.Get(created.ID); !client.IsNotFound(err) {
		t.Errorf("после удаления ожидалась ошибка 404, получено %v", err)
	}
}

// TestServerErrorsBecomeAPIErrors проверяет преобразование ошибок сервера.
func TestServerErrorsBecomeAPIErrors(t *testing.T) {
	srv := newServer(t, false)
	c := client.New(srv.URL)

	cases := []struct {
		name string
		call func() error
		want int
	}{
		{"неверный email", func() error { _, err := c.Create(client.User{Name: "A", Email: "bad", Age: 20}); return err }, 422},
		{"возраст вне границ", func() error { _, err := c.Create(client.User{Name: "A", Email: "a@example.com", Age: 500}); return err }, 422},
		{"нет такого пользователя", func() error { _, err := c.Get(999); return err }, 404},
		{"неверный id", func() error { _, err := c.Get(0); return err }, 400},
		{"удаление несуществующего", func() error { return c.Delete(999) }, 404},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var apiErr *client.APIError
			if err := tc.call(); !errors.As(err, &apiErr) || apiErr.Status != tc.want {
				t.Errorf("ожидалась ошибка сервера с кодом %d, получено %v", tc.want, err)
			}
		})
	}
}

// TestPaginationAndFilters проверяет пагинацию и фильтрацию.
func TestPaginationAndFilters(t *testing.T) {
	srv := newServer(t, false)
	c := client.New(srv.URL)
	for i := 1; i <= 5; i++ {
		if _, err := c.Create(newUser(i)); err != nil {
			t.Fatal(err)
		}
	}

	page, err := c.List(client.ListQuery{Limit: 2, Page: 2})
	if err != nil || len(page.Data) != 2 || page.Data[0].ID != 3 || page.Total != 5 {
		t.Errorf("вторая страница: %+v, %v", page, err)
	}
	byAge, err := c.List(client.ListQuery{MinAge: 23, MaxAge: 24})
	if err != nil || byAge.Total != 2 {
		t.Errorf("фильтр по возрасту: %+v, %v", byAge, err)
	}
	byName, err := c.List(client.ListQuery{Name: "User3"})
	if err != nil || byName.Total != 1 || byName.Data[0].ID != 3 {
		t.Errorf("фильтр по имени: %+v, %v", byName, err)
	}
}

// TestAuthorization проверяет авторизацию клиента.
func TestAuthorization(t *testing.T) {
	srv := newServer(t, true)

	anon := client.New(srv.URL)
	if _, err := anon.List(client.ListQuery{}); !client.IsUnauthorized(err) {
		t.Errorf("без токена ожидалась ошибка 401, получено %v", err)
	}

	c := client.New(srv.URL)
	if err := c.Login("user", "wrong"); !client.IsUnauthorized(err) {
		t.Errorf("неверный пароль: ожидалась ошибка 401, получено %v", err)
	}
	if err := c.Login("nobody", "user123"); !client.IsUnauthorized(err) {
		t.Errorf("неверный логин: ожидалась ошибка 401, получено %v", err)
	}

	if err := c.Login("user", "user123"); err != nil {
		t.Fatal(err)
	}
	if c.Token == "" {
		t.Fatal("после входа токен должен быть сохранён в клиенте")
	}
	if _, err := c.Create(newUser(1)); err != nil {
		t.Errorf("запрос с токеном: %v", err)
	}

	fake := client.New(srv.URL)
	fake.Token = "not-a-real-token"
	if _, err := fake.List(client.ListQuery{}); !client.IsUnauthorized(err) {
		t.Errorf("с выдуманным токеном ожидалась ошибка 401, получено %v", err)
	}

	oldToken := c.Token
	if err := c.Logout(); err != nil {
		t.Fatal(err)
	}
	if c.Token != "" {
		t.Error("после выхода токен в клиенте должен быть очищен")
	}
	reused := client.New(srv.URL)
	reused.Token = oldToken
	if _, err := reused.List(client.ListQuery{}); !client.IsUnauthorized(err) {
		t.Errorf("токен после выхода должен быть недействителен, получено %v", err)
	}
}

// TestConcurrentClients проверяет работу нескольких клиентов.
func TestConcurrentClients(t *testing.T) {
	srv := newServer(t, true)
	const n = 10

	var wg sync.WaitGroup
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := client.New(srv.URL)
			if err := c.Login("user", "user123"); err != nil {
				t.Errorf("клиент %d: вход: %v", i, err)
				return
			}
			u, err := c.Create(newUser(i))
			if err != nil {
				t.Errorf("клиент %d: создание: %v", i, err)
				return
			}
			if err := c.Delete(u.ID); err != nil {
				t.Errorf("клиент %d: удаление: %v", i, err)
			}
		}(i)
	}
	wg.Wait()

	c := client.New(srv.URL)
	if err := c.Login("admin", "admin123"); err != nil {
		t.Fatal(err)
	}
	list, err := c.List(client.ListQuery{})
	if err != nil || list.Total != 0 {
		t.Errorf("после работы клиентов ожидался пустой список, получено %+v, %v", list, err)
	}
}

// TestServerUnavailable проверяет обработку недоступности сервера.
func TestServerUnavailable(t *testing.T) {
	srv := newServer(t, false)
	c := client.New(srv.URL)
	srv.Close()

	_, err := c.List(client.ListQuery{})
	var apiErr *client.APIError
	if err == nil || errors.As(err, &apiErr) {
		t.Errorf("ожидалась ошибка связи, получено %v", err)
	}
}

// TestFormatting проверяет форматирование данных.
func TestFormatting(t *testing.T) {
	u := client.User{ID: 1, Name: "Anna", Email: "anna@example.com", Age: 25}
	if got, want := client.FormatUser(u), "[1] Anna, anna@example.com, возраст 25"; got != want {
		t.Errorf("FormatUser = %q, ожидалось %q", got, want)
	}
	if got := client.FormatTable(nil); got != "(пусто)" {
		t.Errorf("FormatTable(nil) = %q", got)
	}
	table := client.FormatTable([]client.User{u})
	for _, part := range []string{"ID", "Имя", "Email", "Anna", "anna@example.com"} {
		if !strings.Contains(table, part) {
			t.Errorf("в таблице нет %q:\n%s", part, table)
		}
	}
}

// TestConsoleMenu проверяет работу консольного меню.
func TestConsoleMenu(t *testing.T) {
	srv := newServer(t, false)
	input := strings.Join([]string{
		"3", "Anna", "anna@example.com", "25",
		"1", "", "", "", "",
		"2", "999",
		"0",
	}, "\n") + "\n"

	var out bytes.Buffer
	app := &ui.App{Client: client.New(srv.URL), In: bufio.NewScanner(strings.NewReader(input)), Out: &out}
	app.Run()

	text := out.String()
	for _, want := range []string{"Пользователь создан", "Anna", "всего найдено: 1", "Не найдено", "До свидания"} {
		if !strings.Contains(text, want) {
			t.Errorf("в выводе меню нет %q:\n%s", want, text)
		}
	}
}
