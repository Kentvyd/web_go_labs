package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"lab9/api"
)

// main открывает базу и запускает сервер.
func main() {
	addr := flag.String("addr", ":8080", "адрес, на котором слушает сервер")
	dbPath := flag.String("db", "users.db", "файл базы данных SQLite")
	auth := flag.Bool("auth", false, "требовать авторизацию (вход через /login)")
	flag.Parse()

	store, err := api.NewSQLStore(*dbPath)
	if err != nil {
		log.Fatal("Не удалось открыть базу данных: ", err)
	}
	defer store.Close()

	mode := "без авторизации"
	if *auth {
		mode = "с авторизацией (admin/admin123 или user/user123)"
	}
	fmt.Printf("Сервер запущен на %s, база данных: %s, режим: %s\n", *addr, *dbPath, mode)
	log.Fatal(http.ListenAndServe(*addr, api.NewHandler(store, *auth)))
}
