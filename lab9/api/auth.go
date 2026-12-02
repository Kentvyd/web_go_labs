package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

type session struct {
	username string
	expires  time.Time
}

type Auth struct {
	mu       sync.Mutex
	accounts map[string]string
	sessions map[string]session
	ttl      time.Duration
}

func NewAuth() *Auth {
	return &Auth{
		accounts: map[string]string{"admin": "admin123", "user": "user123"},
		sessions: make(map[string]session),
		ttl:      time.Hour,
	}
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

func (a *Auth) username(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	s, ok := a.sessions[token]
	if !ok {
		return "", false
	}
	if time.Now().After(s.expires) {
		delete(a.sessions, token)
		return "", false
	}
	return s.username, true
}

func (a *Auth) login(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return apiError(http.StatusMethodNotAllowed, "метод не поддерживается")
	}

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		return apiError(http.StatusBadRequest, "некорректный JSON")
	}

	want, ok := a.accounts[creds.Username]
	if !ok || subtle.ConstantTimeCompare([]byte(want), []byte(creds.Password)) != 1 {
		return apiError(http.StatusUnauthorized, "неверный логин или пароль")
	}

	token, err := newToken()
	if err != nil {
		return err
	}

	a.mu.Lock()
	a.sessions[token] = session{username: creds.Username, expires: time.Now().Add(a.ttl)}
	a.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{"token": token, "username": creds.Username, "expires_in": int(a.ttl.Seconds())})
	return nil
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return apiError(http.StatusMethodNotAllowed, "метод не поддерживается")
	}
	token := bearerToken(r)
	if _, ok := a.username(token); !ok {
		return apiError(http.StatusUnauthorized, "требуется авторизация")
	}

	a.mu.Lock()
	delete(a.sessions, token)
	a.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (a *Auth) Middleware(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/login", handlerFunc(a.login))
	mux.Handle("/logout", handlerFunc(a.logout))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := a.username(bearerToken(r)); !ok {
			writeError(w, apiError(http.StatusUnauthorized, "требуется авторизация"))
			return
		}
		next.ServeHTTP(w, r)
	}))
	return mux
}

func NewHandler(store Store, requireAuth bool) http.Handler {
	h := (&Server{store: store}).routes()
	if !requireAuth {
		return h
	}
	return NewAuth().Middleware(h)
}
