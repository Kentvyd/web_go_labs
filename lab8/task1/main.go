package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

var ErrNotFound = errors.New("пользователь не найден")

type Store interface {
	List() ([]User, error)
	Get(id int) (User, error)
	Create(u User) (User, error)
	Update(id int, u User) (User, error)
	Delete(id int) error
}

type MemoryStore struct {
	mu     sync.Mutex
	users  map[int]User
	nextID int
}

// NewMemoryStore создаёт хранилище в памяти.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{users: make(map[int]User), nextID: 1}
}

// List возвращает список пользователей.
func (m *MemoryStore) List() ([]User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	list := make([]User, 0, len(m.users))
	for _, u := range m.users {
		list = append(list, u)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}

// Get возвращает пользователя по идентификатору.
func (m *MemoryStore) Get(id int) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	u, ok := m.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// Create добавляет пользователя и присваивает ему идентификатор.
func (m *MemoryStore) Create(u User) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	u.ID = m.nextID
	m.nextID++
	m.users[u.ID] = u
	return u, nil
}

// Update обновляет данные пользователя.
func (m *MemoryStore) Update(id int, u User) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.users[id]; !ok {
		return User{}, ErrNotFound
	}
	u.ID = id
	m.users[id] = u
	return u, nil
}

// Delete удаляет пользователя по идентификатору.
func (m *MemoryStore) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.users[id]; !ok {
		return ErrNotFound
	}
	delete(m.users, id)
	return nil
}

type Server struct {
	store Store
}

// writeJSON отправляет ответ в формате JSON.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// routes связывает маршруты с обработчиками.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", s.handleUsers)
	mux.HandleFunc("/users/", s.handleUser)
	return mux
}

// storeError преобразует ошибку хранилища в HTTP-ответ.
func storeError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "пользователь не найден", http.StatusNotFound)
		return
	}
	http.Error(w, "ошибка сервера", http.StatusInternalServerError)
}

// handleUsers обрабатывает запросы к списку пользователей.
func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		users, err := s.store.List()
		if err != nil {
			storeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, users)
	case http.MethodPost:
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "некорректный JSON", http.StatusBadRequest)
			return
		}
		created, err := s.store.Create(u)
		if err != nil {
			storeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

// handleUser обрабатывает запросы к отдельному пользователю.
func (s *Server) handleUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))
	if err != nil {
		http.Error(w, "некорректный id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		u, err := s.store.Get(id)
		if err != nil {
			storeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, u)
	case http.MethodPut:
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "некорректный JSON", http.StatusBadRequest)
			return
		}
		updated, err := s.store.Update(id, u)
		if err != nil {
			storeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, updated)
	case http.MethodDelete:
		if err := s.store.Delete(id); err != nil {
			storeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

// main запускает REST API.
func main() {
	server := &Server{store: NewMemoryStore()}

	fmt.Println("REST API запущен на http://localhost:9000 (хранилище: память)")
	log.Fatal(http.ListenAndServe(":9000", server.routes()))
}
