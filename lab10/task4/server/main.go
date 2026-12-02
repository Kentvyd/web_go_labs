package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

// loadConfig настраивает TLS с проверкой сертификата клиента.
func loadConfig() (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair("certs/server.pem", "certs/server.key")
	if err != nil {
		return nil, err
	}
	caPEM, err := os.ReadFile("certs/ca.pem")
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("не удалось прочитать certs/ca.pem")
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    pool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS12,
	}, nil
}

// handle обрабатывает защищённое соединение клиента.
func handle(conn net.Conn) {
	defer conn.Close()

	tlsConn := conn.(*tls.Conn)
	if err := tlsConn.Handshake(); err != nil {
		fmt.Println("Рукопожатие не удалось:", err)
		return
	}
	state := tlsConn.ConnectionState()
	name := "неизвестно"
	if len(state.PeerCertificates) > 0 {
		name = state.PeerCertificates[0].Subject.CommonName
	}
	fmt.Printf("Клиент подключился: %s (сертификат «%s» проверен, %s)\n", conn.RemoteAddr(), name, tls.VersionName(state.Version))

	message, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка чтения:", err)
		return
	}
	message = strings.TrimSpace(message)
	fmt.Println("Получено сообщение:", message)
	fmt.Fprintln(conn, "Сообщение получено по защищённому каналу: "+message)
}

// main запускает многопользовательский TLS-сервер.
func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal("Не удалось подготовить TLS (сначала выполните go run ./task4/certgen): ", err)
	}
	listener, err := tls.Listen("tcp", ":9443", cfg)
	if err != nil {
		log.Fatal("Не удалось запустить сервер: ", err)
	}
	defer listener.Close()

	fmt.Println("TLS-сервер слушает порт 9443 (требуется клиентский сертификат)...")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Ошибка подключения:", err)
			continue
		}
		go handle(conn)
	}
}
