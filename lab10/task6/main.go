package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type session struct {
	username string
	csrf     string
	expires  time.Time
}

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type Server struct {
	mu       sync.Mutex
	sessions map[string]*session
	accounts map[string]string
	notes    map[string][]Note
	nextID   int
	ttl      time.Duration
	now      func() time.Time
}

// NewServer создаёт сервер с учебными аккаунтами.
func NewServer() *Server {
	return &Server{
		sessions: make(map[string]*session),
		accounts: map[string]string{"user": "user123", "admin": "admin123"},
		notes:    make(map[string][]Note),
		nextID:   1,
		ttl:      30 * time.Minute,
		now:      time.Now,
	}
}

// randomHex генерирует случайную шестнадцатеричную строку.
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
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

// login создаёт сессию и выдаёт CSRF-токен.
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
	want, ok := s.accounts[creds.Username]
	if !ok || subtle.ConstantTimeCompare([]byte(want), []byte(creds.Password)) != 1 {
		writeErr(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}

	id, csrf := randomHex(32), randomHex(32)
	s.mu.Lock()
	s.sessions[id] = &session{username: creds.Username, csrf: csrf, expires: s.now().Add(s.ttl)}
	s.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    id,
		Path:     "/",
		MaxAge:   int(s.ttl.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]string{"username": creds.Username, "csrf_token": csrf})
}

// protected проверяет сессию и CSRF-токен.
func (s *Server) protected(next func(w http.ResponseWriter, r *http.Request, sess *session)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "требуется вход")
			return
		}

		s.mu.Lock()
		sess, ok := s.sessions[cookie.Value]
		if ok && s.now().After(sess.expires) {
			delete(s.sessions, cookie.Value)
			ok = false
		}
		s.mu.Unlock()
		if !ok {
			writeErr(w, http.StatusUnauthorized, "сессия недействительна или истекла")
			return
		}

		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			given := r.Header.Get("X-CSRF-Token")
			if subtle.ConstantTimeCompare([]byte(given), []byte(sess.csrf)) != 1 {
				writeErr(w, http.StatusForbidden, "неверный или отсутствующий CSRF-токен")
				return
			}
		}
		next(w, r, sess)
	})
}

// me возвращает данные пользователя и CSRF-токен.
func (s *Server) me(w http.ResponseWriter, r *http.Request, sess *session) {
	writeJSON(w, http.StatusOK, map[string]string{"username": sess.username, "csrf_token": sess.csrf})
}

// notesRoot обрабатывает получение и создание заметок.
func (s *Server) notesRoot(w http.ResponseWriter, r *http.Request, sess *session) {
	switch r.Method {
	case http.MethodGet:
		s.mu.Lock()
		list := append([]Note{}, s.notes[sess.username]...)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"notes": list})
	case http.MethodPost:
		var in struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Text) == "" {
			writeErr(w, http.StatusBadRequest, "нужен непустой text")
			return
		}
		s.mu.Lock()
		note := Note{ID: s.nextID, Text: strings.TrimSpace(in.Text)}
		s.nextID++
		s.notes[sess.username] = append(s.notes[sess.username], note)
		s.mu.Unlock()
		writeJSON(w, http.StatusCreated, note)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

// noteByID обрабатывает удаление заметки пользователя.
func (s *Server) noteByID(w http.ResponseWriter, r *http.Request, sess *session) {
	if r.Method != http.MethodDelete {
		writeErr(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/notes/"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "некорректный id")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.notes[sess.username]
	for i, n := range list {
		if n.ID == id {
			s.notes[sess.username] = append(list[:i], list[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeErr(w, http.StatusNotFound, "заметка не найдена")
}

// logout завершает сессию и удаляет cookie.
func (s *Server) logout(w http.ResponseWriter, r *http.Request, sess *session) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}
	cookie, _ := r.Cookie("session_id")
	s.mu.Lock()
	delete(s.sessions, cookie.Value)
	s.mu.Unlock()

	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

// Routes настраивает маршруты с защитой сессий и CSRF.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", s.login)
	mux.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"info": "открытый ресурс"})
	})
	mux.Handle("/api/me", s.protected(s.me))
	mux.Handle("/api/notes", s.protected(s.notesRoot))
	mux.Handle("/api/notes/", s.protected(s.noteByID))
	mux.Handle("/logout", s.protected(s.logout))
	return mux
}

// main запускает сервер с сессиями и защитой от CSRF.
func main() {
	fmt.Println("Сервер с сессиями и защитой от CSRF запущен на http://localhost:8080 (admin/admin123, user/user123)")
	log.Fatal(http.ListenAndServe(":8080", NewServer().Routes()))
}
