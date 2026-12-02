package client

import (
	"net/http"
	"os"
	"strings"
)

// Login выполняет вход и сохраняет токен.
func (c *Client) Login(username, password string) error {
	var resp struct {
		Token string `json:"token"`
	}
	err := c.do(http.MethodPost, "/login", map[string]string{"username": username, "password": password}, &resp)
	if err != nil {
		return err
	}
	c.Token = resp.Token
	return nil
}

// Logout завершает сессию и очищает токен.
func (c *Client) Logout() error {
	err := c.do(http.MethodPost, "/logout", nil, nil)
	c.Token = ""
	return err
}

// SaveToken сохраняет токен в файл.
func (c *Client) SaveToken(path string) error {
	return os.WriteFile(path, []byte(c.Token), 0o600)
}

// LoadToken загружает токен из файла.
func (c *Client) LoadToken(path string) {
	data, err := os.ReadFile(path)
	if err == nil {
		c.Token = strings.TrimSpace(string(data))
	}
}
