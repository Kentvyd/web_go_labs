package main

import (
	"bufio"
	"fmt"
	"os"

	"lab9/client"
	"lab9/ui"
)

const (
	baseURL   = "http://localhost:8080"
	tokenFile = "token.txt"
)

// main выполняет авторизацию и запускает меню.
func main() {
	c := client.New(baseURL)
	c.LoadToken(tokenFile)

	app := &ui.App{
		Client:      c,
		In:          bufio.NewScanner(os.Stdin),
		Out:         os.Stdout,
		AuthEnabled: true,
		Login: func(username, password string) error {
			if err := c.Login(username, password); err != nil {
				return err
			}
			return c.SaveToken(tokenFile)
		},
		Logout: func() error {
			err := c.Logout()
			os.Remove(tokenFile)
			return err
		},
	}

	if c.Token != "" {
		fmt.Println("Найден сохранённый токен сессии (файл token.txt).")
	} else if !app.SignIn() {
		fmt.Println("Вход не выполнен, выход из программы.")
		return
	}
	app.Run()
}
