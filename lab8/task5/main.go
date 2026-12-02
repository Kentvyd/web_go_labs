package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	_ "modernc.org/sqlite"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

var ErrNotFound = errors.New("пользователь не найден")

type Store interface {
	List(p ListParams) ([]User, int, error)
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

type APIError struct {
	Status  int
	Message string
}

// Error возвращает текст ошибки API.
func (e *APIError) Error() string {
	return e.Message
}

// apiError создаёт ошибку API с HTTP-статусом.
func apiError(status int, message string) *APIError {
	return &APIError{Status: status, Message: message}
}

type handlerFunc func(w http.ResponseWriter, r *http.Request) error

// ServeHTTP выполняет обработчик и преобразует ошибку в ответ.
func (f handlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := f(w, r); err != nil {
		writeError(w, err)
	}
}

// writeError отправляет ошибку в формате JSON.
func writeError(w http.ResponseWriter, err error) {
	var apiErr *APIError
	switch {
	case errors.As(err, &apiErr):
		writeJSON(w, apiErr.Status, map[string]string{"error": apiErr.Message})
	case errors.Is(err, ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "пользователь не найден"})
	default:
		log.Println("внутренняя ошибка:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервера"})
	}
}

// normalize удаляет лишние пробелы из данных пользователя.
func (u *User) normalize() {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
}

// validate проверяет данные пользователя.
func (u User) validate() error {
	if u.Name == "" || utf8.RuneCountInString(u.Name) > 100 {
		return apiError(http.StatusUnprocessableEntity, "имя обязательно и не должно быть длиннее 100 символов")
	}
	addr, err := mail.ParseAddress(u.Email)
	if err != nil || addr.Address != u.Email {
		return apiError(http.StatusUnprocessableEntity, "некорректный email")
	}
	if u.Age < 1 || u.Age > 150 {
		return apiError(http.StatusUnprocessableEntity, "возраст должен быть от 1 до 150")
	}
	return nil
}

// decodeUser читает и проверяет данные пользователя из JSON.
func decodeUser(r *http.Request) (User, error) {
	var u User
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&u); err != nil {
		return User{}, apiError(http.StatusBadRequest, "некорректный JSON")
	}
	u.normalize()
	if err := u.validate(); err != nil {
		return User{}, err
	}
	return u, nil
}

// parseID извлекает идентификатор пользователя из адреса.
func parseID(path string) (int, error) {
	id, err := strconv.Atoi(strings.TrimPrefix(path, "/users/"))
	if err != nil || id < 1 {
		return 0, apiError(http.StatusBadRequest, "некорректный id")
	}
	return id, nil
}

// routes связывает маршруты с обработчиками.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/users", handlerFunc(s.handleUsers))
	mux.Handle("/users/", handlerFunc(s.handleUser))
	mux.Handle("/", handlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		return apiError(http.StatusNotFound, "маршрут не найден")
	}))
	return mux
}

// handleUsers обрабатывает запросы к списку пользователей.
func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodGet:
		return s.listUsers(w, r)
	case http.MethodPost:
		return s.createUser(w, r)
	default:
		return apiError(http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

// createUser создаёт пользователя через API.
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) error {
	u, err := decodeUser(r)
	if err != nil {
		return err
	}
	created, err := s.store.Create(u)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, created)
	return nil
}

// handleUser обрабатывает запросы к отдельному пользователю.
func (s *Server) handleUser(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r.URL.Path)
	if err != nil {
		return err
	}

	switch r.Method {
	case http.MethodGet:
		user, err := s.store.Get(id)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, user)
		return nil
	case http.MethodPut:
		u, err := decodeUser(r)
		if err != nil {
			return err
		}
		updated, err := s.store.Update(id, u)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, updated)
		return nil
	case http.MethodDelete:
		if err := s.store.Delete(id); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	default:
		return apiError(http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

type ListParams struct {
	Name   string
	MinAge int
	MaxAge int
	Page   int
	Limit  int
}

type ListResponse struct {
	Data  []User `json:"data"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Total int    `json:"total"`
}

// List возвращает страницу пользователей по фильтрам и общее число записей.
func (s *SQLStore) List(p ListParams) ([]User, int, error) {
	conditions := []string{}
	args := []any{}

	if p.Name != "" {
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+p.Name+"%")
	}
	if p.MinAge > 0 {
		conditions = append(conditions, "age >= ?")
		args = append(args, p.MinAge)
	}
	if p.MaxAge > 0 {
		conditions = append(conditions, "age <= ?")
		args = append(args, p.MaxAge)
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM users"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	pageArgs := append(append([]any{}, args...), p.Limit, (p.Page-1)*p.Limit)
	rows, err := s.db.Query("SELECT id, name, email, age FROM users"+where+" ORDER BY id LIMIT ? OFFSET ?", pageArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

// intParam читает целочисленный параметр запроса.
func intParam(r *http.Request, name string, def int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, apiError(http.StatusBadRequest, "некорректный параметр "+name)
	}
	return n, nil
}

// listUsers формирует страницу списка с учётом фильтров.
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) error {
	page, err := intParam(r, "page", 1)
	if err != nil {
		return err
	}
	limit, err := intParam(r, "limit", 10)
	if err != nil {
		return err
	}
	minAge, err := intParam(r, "min_age", 0)
	if err != nil {
		return err
	}
	maxAge, err := intParam(r, "max_age", 0)
	if err != nil {
		return err
	}

	if page < 1 || limit < 1 {
		return apiError(http.StatusBadRequest, "page и limit должны быть не меньше 1")
	}
	if limit > 100 {
		limit = 100
	}
	if maxAge > 0 && minAge > maxAge {
		return apiError(http.StatusBadRequest, "min_age не может быть больше max_age")
	}

	users, total, err := s.store.List(ListParams{
		Name:   strings.TrimSpace(r.URL.Query().Get("name")),
		MinAge: minAge,
		MaxAge: maxAge,
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		return err
	}

	writeJSON(w, http.StatusOK, ListResponse{Data: users, Page: page, Limit: limit, Total: total})
	return nil
}
