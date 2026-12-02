package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// newHandler создаёт тестовый сервер с временной базой.
func newHandler(t *testing.T) http.Handler {
	t.Helper()
	store, err := NewSQLStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return (&Server{store: store}).routes()
}

// do выполняет тестовый HTTP-запрос.
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("не удалось разобрать ответ %q: %v", rec.Body.String(), err)
	}
	return v
}

// createUser создаёт пользователя через тестовый API.
func createUser(t *testing.T, h http.Handler, name, email string, age int) User {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"email":%q,"age":%d}`, name, email, age)
	rec := do(t, h, http.MethodPost, "/users", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание пользователя: статус %d, ответ %s", rec.Code, rec.Body.String())
	}
	return decode[User](t, rec)
}

// TestCreateUser проверяет создание пользователя.
func TestCreateUser(t *testing.T) {
	h := newHandler(t)
	rec := do(t, h, http.MethodPost, "/users", `{"name":"Anna","email":"anna@example.com","age":25}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("статус %d, ответ %s", rec.Code, rec.Body.String())
	}
	u := decode[User](t, rec)
	if u.ID != 1 || u.Name != "Anna" || u.Email != "anna@example.com" || u.Age != 25 {
		t.Errorf("неожиданный пользователь: %+v", u)
	}
}

// TestCreateUserInvalid проверяет отклонение неверных данных.
func TestCreateUserInvalid(t *testing.T) {
	h := newHandler(t)
	cases := []struct {
		name string
		body string
		want int
	}{
		{"пустое имя", `{"name":"","email":"a@example.com","age":20}`, http.StatusUnprocessableEntity},
		{"имя из пробелов", `{"name":"   ","email":"a@example.com","age":20}`, http.StatusUnprocessableEntity},
		{"неверный email", `{"name":"Anna","email":"not-an-email","age":20}`, http.StatusUnprocessableEntity},
		{"возраст 0", `{"name":"Anna","email":"a@example.com","age":0}`, http.StatusUnprocessableEntity},
		{"возраст 200", `{"name":"Anna","email":"a@example.com","age":200}`, http.StatusUnprocessableEntity},
		{"сломанный JSON", `{"name":`, http.StatusBadRequest},
		{"лишнее поле", `{"name":"Anna","email":"a@example.com","age":20,"role":"admin"}`, http.StatusBadRequest},
		{"пустое тело", ``, http.StatusBadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/users", c.body)
			if rec.Code != c.want {
				t.Errorf("статус %d, ожидался %d, ответ %s", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

// TestErrorFormat проверяет единый формат ошибок.
func TestErrorFormat(t *testing.T) {
	h := newHandler(t)
	rec := do(t, h, http.MethodGet, "/users/999", "")
	body := decode[map[string]string](t, rec)
	if body["error"] == "" {
		t.Errorf("в ответе нет поля error: %s", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
}

// TestListUsers проверяет получение списка пользователей.
func TestListUsers(t *testing.T) {
	h := newHandler(t)

	rec := do(t, h, http.MethodGet, "/users", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Errorf("ожидался пустой список, получено %s", rec.Body.String())
	}

	createUser(t, h, "Anna", "anna@example.com", 25)
	createUser(t, h, "Boris", "boris@example.com", 30)

	resp := decode[ListResponse](t, do(t, h, http.MethodGet, "/users", ""))
	if len(resp.Data) != 2 || resp.Total != 2 || resp.Page != 1 || resp.Limit != 10 {
		t.Errorf("неожиданный ответ: %+v", resp)
	}
}

// TestGetUser проверяет получение пользователя по идентификатору.
func TestGetUser(t *testing.T) {
	h := newHandler(t)
	created := createUser(t, h, "Anna", "anna@example.com", 25)

	rec := do(t, h, http.MethodGet, fmt.Sprintf("/users/%d", created.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус %d", rec.Code)
	}
	if got := decode[User](t, rec); got != created {
		t.Errorf("получен %+v, ожидался %+v", got, created)
	}

	for path, want := range map[string]int{
		"/users/999": http.StatusNotFound,
		"/users/abc": http.StatusBadRequest,
		"/users/0":   http.StatusBadRequest,
	} {
		if rec := do(t, h, http.MethodGet, path, ""); rec.Code != want {
			t.Errorf("GET %s: статус %d, ожидался %d", path, rec.Code, want)
		}
	}
}

// TestUpdateUser проверяет обновление пользователя.
func TestUpdateUser(t *testing.T) {
	h := newHandler(t)
	createUser(t, h, "Anna", "anna@example.com", 25)

	rec := do(t, h, http.MethodPut, "/users/1", `{"name":"Anna P","email":"anna.p@example.com","age":26}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус %d, ответ %s", rec.Code, rec.Body.String())
	}
	if u := decode[User](t, rec); u.ID != 1 || u.Name != "Anna P" || u.Age != 26 {
		t.Errorf("неожиданный ответ: %+v", u)
	}

	got := decode[User](t, do(t, h, http.MethodGet, "/users/1", ""))
	if got.Name != "Anna P" || got.Email != "anna.p@example.com" {
		t.Errorf("после обновления: %+v", got)
	}

	cases := []struct {
		name string
		path string
		body string
		want int
	}{
		{"нет такого пользователя", "/users/999", `{"name":"X","email":"x@example.com","age":20}`, http.StatusNotFound},
		{"неверные данные", "/users/1", `{"name":"","email":"x@example.com","age":20}`, http.StatusUnprocessableEntity},
		{"сломанный JSON", "/users/1", `{`, http.StatusBadRequest},
		{"неверный id", "/users/abc", `{"name":"X","email":"x@example.com","age":20}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := do(t, h, http.MethodPut, c.path, c.body); rec.Code != c.want {
				t.Errorf("статус %d, ожидался %d", rec.Code, c.want)
			}
		})
	}
}

// TestDeleteUser проверяет удаление пользователя.
func TestDeleteUser(t *testing.T) {
	h := newHandler(t)
	createUser(t, h, "Anna", "anna@example.com", 25)

	if rec := do(t, h, http.MethodDelete, "/users/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("статус %d", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, "/users/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("после удаления статус %d, ожидался 404", rec.Code)
	}
	if rec := do(t, h, http.MethodDelete, "/users/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("повторное удаление: статус %d, ожидался 404", rec.Code)
	}
	if rec := do(t, h, http.MethodDelete, "/users/abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("неверный id: статус %d, ожидался 400", rec.Code)
	}
}

// fiveUsers создаёт пять пользователей для проверки списка.
func fiveUsers(t *testing.T, h http.Handler) {
	t.Helper()
	createUser(t, h, "Anna", "anna@example.com", 20)
	createUser(t, h, "Boris", "boris@example.com", 30)
	createUser(t, h, "Anton", "anton@example.com", 40)
	createUser(t, h, "Clara", "clara@example.com", 50)
	createUser(t, h, "Dmitry", "dmitry@example.com", 60)
}

// TestPagination проверяет разбиение списка на страницы.
func TestPagination(t *testing.T) {
	h := newHandler(t)
	fiveUsers(t, h)

	resp := decode[ListResponse](t, do(t, h, http.MethodGet, "/users?limit=2&page=2", ""))
	if len(resp.Data) != 2 || resp.Data[0].ID != 3 || resp.Data[1].ID != 4 || resp.Total != 5 || resp.Page != 2 || resp.Limit != 2 {
		t.Errorf("вторая страница: %+v", resp)
	}

	resp = decode[ListResponse](t, do(t, h, http.MethodGet, "/users?limit=2&page=3", ""))
	if len(resp.Data) != 1 || resp.Data[0].ID != 5 {
		t.Errorf("третья страница: %+v", resp)
	}

	resp = decode[ListResponse](t, do(t, h, http.MethodGet, "/users?limit=2&page=10", ""))
	if len(resp.Data) != 0 || resp.Total != 5 {
		t.Errorf("страница за пределами списка: %+v", resp)
	}

	resp = decode[ListResponse](t, do(t, h, http.MethodGet, "/users?limit=1000", ""))
	if resp.Limit != 100 {
		t.Errorf("limit = %d, ожидалось 100", resp.Limit)
	}
}

// TestFilters проверяет фильтрацию пользователей.
func TestFilters(t *testing.T) {
	h := newHandler(t)
	fiveUsers(t, h)

	cases := []struct {
		query string
		want  int
	}{
		{"name=An", 2},
		{"name=an&min_age=30", 1},
		{"min_age=40", 3},
		{"max_age=30", 2},
		{"min_age=30&max_age=50", 3},
		{"name=Nobody", 0},
	}
	for _, c := range cases {
		t.Run(c.query, func(t *testing.T) {
			resp := decode[ListResponse](t, do(t, h, http.MethodGet, "/users?"+c.query, ""))
			if resp.Total != c.want || len(resp.Data) != c.want {
				t.Errorf("total=%d, записей=%d, ожидалось %d", resp.Total, len(resp.Data), c.want)
			}
		})
	}
}

// TestInvalidQueryParams проверяет обработку неверных параметров.
func TestInvalidQueryParams(t *testing.T) {
	h := newHandler(t)
	for _, query := range []string{"page=0", "page=abc", "limit=0", "limit=-1", "min_age=-5", "min_age=50&max_age=10"} {
		t.Run(query, func(t *testing.T) {
			if rec := do(t, h, http.MethodGet, "/users?"+query, ""); rec.Code != http.StatusBadRequest {
				t.Errorf("статус %d, ожидался 400", rec.Code)
			}
		})
	}
}

// TestMethodNotAllowed проверяет обработку неподдерживаемого метода.
func TestMethodNotAllowed(t *testing.T) {
	h := newHandler(t)
	createUser(t, h, "Anna", "anna@example.com", 25)

	cases := []struct{ method, path string }{
		{http.MethodPatch, "/users"},
		{http.MethodDelete, "/users"},
		{http.MethodPost, "/users/1"},
	}
	for _, c := range cases {
		if rec := do(t, h, c.method, c.path, ""); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s: статус %d, ожидался 405", c.method, c.path, rec.Code)
		}
	}
}

// TestUnknownRoute проверяет ответ на неизвестный маршрут.
func TestUnknownRoute(t *testing.T) {
	h := newHandler(t)
	rec := do(t, h, http.MethodGet, "/nothing", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("статус %d, ожидался 404", rec.Code)
	}
	if body := decode[map[string]string](t, rec); body["error"] == "" {
		t.Errorf("в ответе нет поля error: %s", rec.Body.String())
	}
}
