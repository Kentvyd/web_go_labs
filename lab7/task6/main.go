package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

//go:embed index.html
var page string

//go:embed style.css
var styles string

//go:embed script.js
var script string

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]bool
}

// add регистрирует клиента чата.
func (h *Hub) add(c *websocket.Conn) {
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
}

// remove удаляет клиента чата.
func (h *Hub) remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

// broadcast рассылает сообщение всем клиентам.
func (h *Hub) broadcast(msg string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.clients {
		if err := c.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
			c.Close()
			delete(h.clients, c)
		}
	}
}

// wsHandler обрабатывает соединение клиента чата.
func (h *Hub) wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Ошибка перехода на веб-сокет:", err)
		return
	}
	defer conn.Close()

	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Аноним"
	}

	h.add(conn)
	h.broadcast("Участник " + name + " вошёл в чат")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		h.broadcast(name + ": " + string(msg))
	}

	h.remove(conn)
	h.broadcast("Участник " + name + " вышел из чата")
}

// main запускает многопользовательский чат на веб-сокетах.
func main() {
	hub := &Hub{clients: make(map[*websocket.Conn]bool)}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		fmt.Fprint(w, styles)
	})
	http.HandleFunc("/script.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		fmt.Fprint(w, script)
	})
	http.HandleFunc("/ws", hub.wsHandler)

	fmt.Println("Чат запущен: http://localhost:8080 (откройте страницу в двух вкладках)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
