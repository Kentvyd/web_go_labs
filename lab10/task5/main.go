package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

type Claims struct {
	Username string `json:"sub"`
	Role     string `json:"role"`
	Expires  int64  `json:"exp"`
}

var (
	errInvalidToken = errors.New("неверный токен")
	errExpiredToken = errors.New("срок действия токена истёк")
)

var b64 = base64.RawURLEncoding

// sign вычисляет подпись HMAC-SHA256.
func sign(secret []byte, data string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(data))
	return b64.EncodeToString(mac.Sum(nil))
}

// createToken формирует токен JWT.
func createToken(secret []byte, c Claims) (string, error) {
	header := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	body := header + "." + b64.EncodeToString(payload)
	return body + "." + sign(secret, body), nil
}

// parseToken проверяет подпись и срок действия токена.
func parseToken(secret []byte, token string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errInvalidToken
	}

	headerJSON, err := b64.DecodeString(parts[0])
	if err != nil {
		return Claims{}, errInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil || header.Alg != "HS256" {
		return Claims{}, errInvalidToken
	}

	expected := sign(secret, parts[0]+"."+parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Claims{}, errInvalidToken
	}

	payloadJSON, err := b64.DecodeString(parts[1])
	if err != nil {
		return Claims{}, errInvalidToken
	}
	var c Claims
	if err := json.Unmarshal(payloadJSON, &c); err != nil {
		return Claims{}, errInvalidToken
	}
	if now.Unix() >= c.Expires {
		return Claims{}, errExpiredToken
	}
	return c, nil
}

type account struct {
	passwordHash string
	role         string
}

// hashPassword вычисляет учебный хэш пароля.
func hashPassword(password string) string {
	sum := sha256.Sum256([]byte("lab10:" + password))
	return hex.EncodeToString(sum[:])
}

type Server struct {
	secret   []byte
	accounts map[string]account
	ttl      time.Duration
	now      func() time.Time
}

// NewServer создаёт сервер с учебными аккаунтами.
func NewServer(secret []byte) *Server {
	return &Server{
		secret: secret,
		ttl:    15 * time.Minute,
		now:    time.Now,
		accounts: map[string]account{
			"admin": {hashPassword("admin123"), "admin"},
			"user":  {hashPassword("user123"), "user"},
		},
	}
}

// writeJSON отправляет ответ в формате JSON.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeErr отправляет ошибку в формате JSON.
func writeErr(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// login проверяет учётные данные и выдаёт JWT.
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		writeErr(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	acc, ok := s.accounts[creds.Username]
	given := hashPassword(creds.Password)
	if !ok || subtle.ConstantTimeCompare([]byte(acc.passwordHash), []byte(given)) != 1 {
		writeErr(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}

	token, err := createToken(s.secret, Claims{Username: creds.Username, Role: acc.role, Expires: s.now().Add(s.ttl).Unix()})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "не удалось создать токен")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "role": acc.role, "expires_in": int(s.ttl.Seconds())})
}

type ctxKey struct{}

// authenticate проверяет токен и сохраняет его данные в контексте.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeErr(w, http.StatusUnauthorized, "требуется токен")
			return
		}
		claims, err := parseToken(s.secret, strings.TrimPrefix(header, "Bearer "), s.now())
		if err != nil {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
	})
}

// requireRole проверяет роль пользователя.
func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := r.Context().Value(ctxKey{}).(Claims)
		if claims.Role != role {
			writeErr(w, http.StatusForbidden, "недостаточно прав: нужна роль "+role)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// claimsOf извлекает данные пользователя из контекста.
func claimsOf(r *http.Request) Claims {
	claims, _ := r.Context().Value(ctxKey{}).(Claims)
	return claims
}

// onlyGet проверяет метод GET.
func onlyGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return false
	}
	return true
}

// publicInfo возвращает общедоступную информацию.
func (s *Server) publicInfo(w http.ResponseWriter, r *http.Request) {
	if onlyGet(w, r) {
		writeJSON(w, http.StatusOK, map[string]string{"info": "открытый ресурс: токен не нужен"})
	}
}

// profile возвращает профиль авторизованного пользователя.
func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	if onlyGet(w, r) {
		c := claimsOf(r)
		writeJSON(w, http.StatusOK, map[string]string{"username": c.Username, "role": c.Role})
	}
}

// reports возвращает защищённый ресурс для обеих ролей.
func (s *Server) reports(w http.ResponseWriter, r *http.Request) {
	if onlyGet(w, r) {
		writeJSON(w, http.StatusOK, map[string]any{"for": claimsOf(r).Username, "reports": []string{"Отчёт за январь", "Отчёт за февраль"}})
	}
}

// adminUsers возвращает список аккаунтов для администратора.
func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	if !onlyGet(w, r) {
		return
	}
	names := make([]string, 0, len(s.accounts))
	for name := range s.accounts {
		names = append(names, name)
	}
	sort.Strings(names)

	users := make([]map[string]string, 0, len(names))
	for _, name := range names {
		users = append(users, map[string]string{"username": name, "role": s.accounts[name].role})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// Routes настраивает маршруты и проверки доступа.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", s.login)
	mux.HandleFunc("/public/info", s.publicInfo)
	mux.Handle("/api/profile", s.authenticate(http.HandlerFunc(s.profile)))
	mux.Handle("/api/reports", s.authenticate(http.HandlerFunc(s.reports)))
	mux.Handle("/api/admin/users", s.authenticate(requireRole("admin", http.HandlerFunc(s.adminUsers))))
	return mux
}

// main запускает сервер с авторизацией JWT.
func main() {
	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			log.Fatal(err)
		}
		fmt.Println("JWT_SECRET не задан: создан случайный ключ (после перезапуска старые токены перестанут работать).")
	}
	fmt.Println("Сервер с JWT запущен на http://localhost:8080 (admin/admin123, user/user123)")
	log.Fatal(http.ListenAndServe(":8080", NewServer(secret).Routes()))
}
