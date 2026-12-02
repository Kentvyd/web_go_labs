package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type env struct {
	srv *httptest.Server
	s   *Server
}

// newEnv запускает тестовый сервер.
func newEnv(t *testing.T) *env {
	t.Helper()
	s := NewServer()
	srv := httptest.NewServer(s.Routes())
	t.Cleanup(srv.Close)
	return &env{srv: srv, s: s}
}

// browser создаёт HTTP-клиента с хранилищем cookie.
func (e *env) browser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

// call отправляет тестовый HTTP-запрос.
func (e *env) call(t *testing.T, c *http.Client, method, path, csrf, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, e.srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data)
}

// login выполняет вход и возвращает CSRF-токен.
func (e *env) login(t *testing.T, c *http.Client, user, password string) string {
	t.Helper()
	code, body := e.call(t, c, http.MethodPost, "/login", "", `{"username":"`+user+`","password":"`+password+`"}`)
	if code != http.StatusOK {
		t.Fatalf("вход %s: статус %d, ответ %s", user, code, body)
	}
	var resp struct {
		CSRF string `json:"csrf_token"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil || resp.CSRF == "" {
		t.Fatalf("в ответе нет csrf_token: %s", body)
	}
	return resp.CSRF
}

// TestSessionCookieFlags проверяет защитные атрибуты cookie.
func TestSessionCookieFlags(t *testing.T) {
	e := newEnv(t)
	resp, err := http.Post(e.srv.URL+"/login", "application/json", strings.NewReader(`{"username":"user","password":"user123"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var found *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "session_id" {
			found = c
		}
	}
	if found == nil {
		t.Fatal("cookie session_id не выдана")
	}
	if !found.HttpOnly {
		t.Error("cookie должна быть HttpOnly")
	}
	if found.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, ожидалось Lax", found.SameSite)
	}
	if len(found.Value) < 32 {
		t.Errorf("идентификатор сессии слишком короткий: %q", found.Value)
	}
}

// TestLoginFailures проверяет отказы при входе.
func TestLoginFailures(t *testing.T) {
	e := newEnv(t)
	c := e.browser(t)
	if code, _ := e.call(t, c, http.MethodPost, "/login", "", `{"username":"user","password":"wrong"}`); code != http.StatusUnauthorized {
		t.Errorf("неверный пароль: статус %d", code)
	}
	if code, _ := e.call(t, c, http.MethodPost, "/login", "", `{`); code != http.StatusBadRequest {
		t.Errorf("сломанный JSON: статус %d", code)
	}
	if code, _ := e.call(t, c, http.MethodGet, "/api/me", "", ""); code != http.StatusUnauthorized {
		t.Errorf("без входа: статус %d", code)
	}
}

// TestCSRFProtection проверяет отклонение запроса без верного CSRF-токена.
func TestCSRFProtection(t *testing.T) {
	e := newEnv(t)
	c := e.browser(t)
	csrf := e.login(t, c, "user", "user123")

	note := `{"text":"купить хлеб"}`
	if code, _ := e.call(t, c, http.MethodPost, "/api/notes", "", note); code != http.StatusForbidden {
		t.Errorf("без CSRF-токена: статус %d, ожидался 403", code)
	}
	if code, _ := e.call(t, c, http.MethodPost, "/api/notes", "wrong-token", note); code != http.StatusForbidden {
		t.Errorf("с неверным CSRF-токеном: статус %d, ожидался 403", code)
	}
	if code, body := e.call(t, c, http.MethodGet, "/api/notes", "", ""); code != http.StatusOK || strings.Contains(body, "купить") {
		t.Errorf("после отклонённых запросов список должен быть пустым: %d %s", code, body)
	}

	if code, body := e.call(t, c, http.MethodPost, "/api/notes", csrf, note); code != http.StatusCreated {
		t.Fatalf("с верным CSRF-токеном: статус %d, ответ %s", code, body)
	}
	if code, body := e.call(t, c, http.MethodGet, "/api/notes", "", ""); code != http.StatusOK || !strings.Contains(body, "купить хлеб") {
		t.Errorf("заметка должна появиться в списке: %d %s", code, body)
	}
}

// TestCSRFOnDeleteAndLogout проверяет CSRF-защиту удаления и выхода.
func TestCSRFOnDeleteAndLogout(t *testing.T) {
	e := newEnv(t)
	c := e.browser(t)
	csrf := e.login(t, c, "user", "user123")
	e.call(t, c, http.MethodPost, "/api/notes", csrf, `{"text":"заметка"}`)

	if code, _ := e.call(t, c, http.MethodDelete, "/api/notes/1", "", ""); code != http.StatusForbidden {
		t.Errorf("DELETE без токена: статус %d, ожидался 403", code)
	}
	if code, _ := e.call(t, c, http.MethodDelete, "/api/notes/1", csrf, ""); code != http.StatusNoContent {
		t.Errorf("DELETE с токеном: статус %d, ожидался 204", code)
	}
	if code, _ := e.call(t, c, http.MethodDelete, "/api/notes/1", csrf, ""); code != http.StatusNotFound {
		t.Errorf("повторный DELETE: статус %d, ожидался 404", code)
	}

	if code, _ := e.call(t, c, http.MethodPost, "/logout", "", ""); code != http.StatusForbidden {
		t.Errorf("выход без токена: статус %d, ожидался 403", code)
	}
	if code, _ := e.call(t, c, http.MethodPost, "/logout", csrf, ""); code != http.StatusNoContent {
		t.Errorf("выход с токеном: статус %d, ожидался 204", code)
	}
	if code, _ := e.call(t, c, http.MethodGet, "/api/notes", "", ""); code != http.StatusUnauthorized {
		t.Errorf("после выхода: статус %d, ожидался 401", code)
	}
}

// TestUsersAreIsolated проверяет изоляцию данных пользователей.
func TestUsersAreIsolated(t *testing.T) {
	e := newEnv(t)
	alice, bob := e.browser(t), e.browser(t)
	aliceCSRF := e.login(t, alice, "user", "user123")
	e.login(t, bob, "admin", "admin123")

	e.call(t, alice, http.MethodPost, "/api/notes", aliceCSRF, `{"text":"секрет пользователя user"}`)
	if _, body := e.call(t, bob, http.MethodGet, "/api/notes", "", ""); strings.Contains(body, "секрет") {
		t.Errorf("заметки одного пользователя видны другому: %s", body)
	}
	if code, _ := e.call(t, bob, http.MethodPost, "/api/notes", aliceCSRF, `{"text":"x"}`); code != http.StatusForbidden {
		t.Errorf("чужой CSRF-токен принят: статус %d", code)
	}
}

// TestSessionExpires проверяет истечение срока сессии.
func TestSessionExpires(t *testing.T) {
	e := newEnv(t)
	current := time.Now()
	e.s.now = func() time.Time { return current }

	c := e.browser(t)
	e.login(t, c, "user", "user123")
	if code, _ := e.call(t, c, http.MethodGet, "/api/me", "", ""); code != http.StatusOK {
		t.Fatalf("свежая сессия: статус %d", code)
	}

	current = current.Add(31 * time.Minute)
	if code, _ := e.call(t, c, http.MethodGet, "/api/me", "", ""); code != http.StatusUnauthorized {
		t.Errorf("просроченная сессия: статус %d, ожидался 401", code)
	}
}

// TestNewLoginNewSession проверяет создание новой сессии при входе.
func TestNewLoginNewSession(t *testing.T) {
	e := newEnv(t)
	first := e.login(t, e.browser(t), "user", "user123")
	second := e.login(t, e.browser(t), "user", "user123")
	if first == second {
		t.Error("CSRF-токены разных сессий должны отличаться")
	}
}
