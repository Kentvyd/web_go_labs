package main

import (
	"bufio"
	"os"

	"lab9/client"
	"lab9/ui"
)

// main запускает консольное меню клиента.
func main() {
	app := &ui.App{
		Client: client.New("http://localhost:8080"),
		In:     bufio.NewScanner(os.Stdin),
		Out:    os.Stdout,
	}
	app.Run()
}
