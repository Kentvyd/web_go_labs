package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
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

type SQLStore struct {
	db *sql.DB
}

// NewSQLStore открывает SQLite и создаёт таблицу пользователей.
func NewSQLStore(dsn string) (*SQLStore, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		name  TEXT    NOT NULL,
		email TEXT    NOT NULL,
		age   INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &SQLStore{db: db}, nil
}

// Close закрывает подключение к базе данных.
func (s *SQLStore) Close() error {
	return s.db.Close()
}

// List возвращает список пользователей.
func (s *SQLStore) List() ([]User, error) {
	rows, err := s.db.Query("SELECT id, name, email, age FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Get возвращает пользователя по идентификатору.
func (s *SQLStore) Get(id int) (User, error) {
	var u User
	err := s.db.QueryRow("SELECT id, name, email, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Email, &u.Age)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// Create добавляет пользователя и присваивает ему идентификатор.
func (s *SQLStore) Create(u User) (User, error) {
	res, err := s.db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", u.Name, u.Email, u.Age)
	if err != nil {
		return User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}
	u.ID = int(id)
	return u, nil
}

// Update обновляет данные пользователя.
func (s *SQLStore) Update(id int, u User) (User, error) {
	res, err := s.db.Exec("UPDATE users SET name = ?, email = ?, age = ? WHERE id = ?", u.Name, u.Email, u.Age, id)
	if err != nil {
		return User{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return User{}, err
	}
	if n == 0 {
		return User{}, ErrNotFound
	}
	u.ID = id
	return u, nil
}

// Delete удаляет пользователя по идентификатору.
func (s *SQLStore) Delete(id int) error {
	res, err := s.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// main запускает REST API.
func main() {
	store, err := NewSQLStore("users.db")
	if err != nil {
		log.Fatal("Не удалось открыть базу данных: ", err)
	}
	defer store.Close()

	server := &Server{store: store}

	fmt.Println("REST API запущен на http://localhost:9000 (база данных: users.db)")
	log.Fatal(http.ListenAndServe(":9000", server.routes()))
}
