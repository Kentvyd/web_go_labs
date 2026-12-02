package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

type ListResponse struct {
	Data  []User `json:"data"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Total int    `json:"total"`
}

type ListQuery struct {
	Name   string
	MinAge int
	MaxAge int
	Page   int
	Limit  int
}

type APIError struct {
	Status  int
	Message string
}

// Error формирует сообщение об ошибке API.
func (e *APIError) Error() string {
	return fmt.Sprintf("сервер вернул %d: %s", e.Status, e.Message)
}

// IsUnauthorized проверяет ошибку авторизации.
func IsUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized
}

// IsNotFound проверяет ошибку отсутствия ресурса.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound
}

type Client struct {
	BaseURL string
	Token   string
	http    *http.Client
}

// New создаёт клиента для указанного сервера.
func New(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// do отправляет HTTP-запрос и разбирает ответ.
func (c *Client) do(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("не удалось связаться с сервером: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		msg := e.Error
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return &APIError{Status: resp.StatusCode, Message: msg}
	}

	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("не удалось разобрать ответ сервера: %w", err)
	}
	return nil
}

// List запрашивает список пользователей с фильтрами.
func (c *Client) List(q ListQuery) (ListResponse, error) {
	v := url.Values{}
	if q.Name != "" {
		v.Set("name", q.Name)
	}
	if q.MinAge > 0 {
		v.Set("min_age", strconv.Itoa(q.MinAge))
	}
	if q.MaxAge > 0 {
		v.Set("max_age", strconv.Itoa(q.MaxAge))
	}
	if q.Page > 0 {
		v.Set("page", strconv.Itoa(q.Page))
	}
	if q.Limit > 0 {
		v.Set("limit", strconv.Itoa(q.Limit))
	}

	path := "/users"
	if enc := v.Encode(); enc != "" {
		path += "?" + enc
	}

	var resp ListResponse
	err := c.do(http.MethodGet, path, nil, &resp)
	return resp, err
}

// Get запрашивает пользователя по идентификатору.
func (c *Client) Get(id int) (User, error) {
	var u User
	err := c.do(http.MethodGet, "/users/"+strconv.Itoa(id), nil, &u)
	return u, err
}

// Create отправляет запрос на создание пользователя.
func (c *Client) Create(u User) (User, error) {
	var created User
	err := c.do(http.MethodPost, "/users", u, &created)
	return created, err
}

// Update отправляет запрос на обновление пользователя.
func (c *Client) Update(id int, u User) (User, error) {
	var updated User
	err := c.do(http.MethodPut, "/users/"+strconv.Itoa(id), u, &updated)
	return updated, err
}

// Delete отправляет запрос на удаление пользователя.
func (c *Client) Delete(id int) error {
	return c.do(http.MethodDelete, "/users/"+strconv.Itoa(id), nil, nil)
}
