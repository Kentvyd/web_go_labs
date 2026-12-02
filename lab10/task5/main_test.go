package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var testSecret = []byte("test-secret-key")

// newTestServer создаёт тестовый сервер с заданным ключом.
func newTestServer() (*Server, http.Handler) {
	s := NewServer(testSecret)
	return s, s.Routes()
}

// do выполняет тестовый HTTP-запрос.
func do(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// loginToken выполняет вход и возвращает токен.
func loginToken(t *testing.T, h http.Handler, user, password string) string {
	t.Helper()
	rec := do(h, http.MethodPost, "/login", "", `{"username":"`+user+`","password":"`+password+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("вход %s: статус %d, ответ %s", user, rec.Code, rec.Body.String())
	}
	var resp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Token == "" {
		t.Fatalf("в ответе нет токена: %s", rec.Body.String())
	}
	return resp.Token
}

// TestLoginSuccess проверяет успешный вход.
func TestLoginSuccess(t *testing.T) {
	_, h := newTestServer()
	for user, role := range map[string]string{"user": "user", "admin": "admin"} {
		password := user + "123"
		token := loginToken(t, h, user, password)
		if len(strings.Split(token, ".")) != 3 {
			t.Errorf("токен %q не состоит из трёх частей", token)
		}
		claims, err := parseToken(testSecret, token, time.Now())
		if err != nil || claims.Username != user || claims.Role != role {
			t.Errorf("данные в токене: %+v, %v", claims, err)
		}
	}
}

// TestLoginFailures проверяет отказы при входе.
func TestLoginFailures(t *testing.T) {
	_, h := newTestServer()
	cases := []struct {
		name   string
		method string
		body   string
		want   int
	}{
		{"неверный пароль", http.MethodPost, `{"username":"user","password":"wrong"}`, http.StatusUnauthorized},
		{"неизвестный логин", http.MethodPost, `{"username":"nobody","password":"user123"}`, http.StatusUnauthorized},
		{"сломанный JSON", http.MethodPost, `{`, http.StatusBadRequest},
		{"метод GET", http.MethodGet, ``, http.StatusMethodNotAllowed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := do(h, c.method, "/login", "", c.body); rec.Code != c.want {
				t.Errorf("статус %d, ожидался %d", rec.Code, c.want)
			}
		})
	}
}

// TestPublicNeedsNoToken проверяет доступ к открытому ресурсу.
func TestPublicNeedsNoToken(t *testing.T) {
	_, h := newTestServer()
	if rec := do(h, http.MethodGet, "/public/info", "", ""); rec.Code != http.StatusOK {
		t.Errorf("статус %d", rec.Code)
	}
}

// TestProfileWithValidToken проверяет доступ с действующим токеном.
func TestProfileWithValidToken(t *testing.T) {
	_, h := newTestServer()
	token := loginToken(t, h, "user", "user123")
	rec := do(h, http.MethodGet, "/api/profile", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус %d, ответ %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	json.Unmarshal(rec.Body.Bytes(), &body)
	if body["username"] != "user" || body["role"] != "user" {
		t.Errorf("неожиданный ответ: %v", body)
	}
}

// TestInvalidTokens проверяет отклонение недействительных токенов.
func TestInvalidTokens(t *testing.T) {
	_, h := newTestServer()
	valid := loginToken(t, h, "user", "user123")
	parts := strings.Split(valid, ".")

	flip := "A"
	if strings.HasSuffix(valid, "A") {
		flip = "B"
	}
	forgedPayload := b64.EncodeToString([]byte(`{"sub":"user","role":"admin","exp":99999999999}`))
	noneHeader := b64.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	otherSecretToken, _ := createToken([]byte("another-secret"), Claims{Username: "user", Role: "user", Expires: time.Now().Add(time.Hour).Unix()})

	cases := []struct {
		name  string
		token string
	}{
		{"мусор вместо токена", "not-a-token"},
		{"две части вместо трёх", parts[0] + "." + parts[1]},
		{"изменена подпись", valid[:len(valid)-1] + flip},
		{"подменены данные (роль admin), подпись старая", parts[0] + "." + forgedPayload + "." + parts[2]},
		{"алгоритм none без подписи", noneHeader + "." + parts[1] + "."},
		{"подпись другим ключом", otherSecretToken},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := do(h, http.MethodGet, "/api/profile", c.token, ""); rec.Code != http.StatusUnauthorized {
				t.Errorf("статус %d, ожидался 401", rec.Code)
			}
		})
	}

	if rec := do(h, http.MethodGet, "/api/profile", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("без токена: статус %d, ожидался 401", rec.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Basic "+valid)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("схема Basic: статус %d, ожидался 401", rec.Code)
	}
}

// TestExpiredToken проверяет отказ при просроченном токене.
func TestExpiredToken(t *testing.T) {
	s, h := newTestServer()
	current := time.Now()
	s.now = func() time.Time { return current }

	token := loginToken(t, h, "user", "user123")
	if rec := do(h, http.MethodGet, "/api/profile", token, ""); rec.Code != http.StatusOK {
		t.Fatalf("свежий токен: статус %d", rec.Code)
	}

	current = current.Add(16 * time.Minute)
	rec := do(h, http.MethodGet, "/api/profile", token, "")
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "срок действия токена истёк") {
		t.Errorf("просроченный токен: статус %d, ответ %s", rec.Code, rec.Body.String())
	}
}

// TestRoles проверяет ограничения доступа по ролям.
func TestRoles(t *testing.T) {
	_, h := newTestServer()
	userToken := loginToken(t, h, "user", "user123")
	adminToken := loginToken(t, h, "admin", "admin123")

	cases := []struct {
		name  string
		path  string
		token string
		want  int
	}{
		{"админский ресурс без токена", "/api/admin/users", "", http.StatusUnauthorized},
		{"админский ресурс для user", "/api/admin/users", userToken, http.StatusForbidden},
		{"админский ресурс для admin", "/api/admin/users", adminToken, http.StatusOK},
		{"общий ресурс для user", "/api/reports", userToken, http.StatusOK},
		{"общий ресурс для admin", "/api/reports", adminToken, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if rec := do(h, http.MethodGet, c.path, c.token, ""); rec.Code != c.want {
				t.Errorf("статус %d, ожидался %d", rec.Code, c.want)
			}
		})
	}
}

// TestMethodNotAllowedOnProtected проверяет отказ при неподдерживаемом методе.
func TestMethodNotAllowedOnProtected(t *testing.T) {
	_, h := newTestServer()
	token := loginToken(t, h, "user", "user123")
	if rec := do(h, http.MethodPost, "/api/profile", token, ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("статус %d, ожидался 405", rec.Code)
	}
}
