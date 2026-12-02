package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"os"
	"strings"
)

// main подключается к TLS-серверу и обменивается сообщениями.
func main() {
	noCert := flag.Bool("nocert", false, "не предъявлять клиентский сертификат (сервер должен отклонить)")
	noCA := flag.Bool("noca", false, "не доверять корневому сертификату (клиент должен отклонить сервер)")
	flag.Parse()

	cfg := &tls.Config{MinVersion: tls.VersionTLS12}

	if !*noCA {
		caPEM, err := os.ReadFile("certs/ca.pem")
		if err != nil {
			fmt.Println("Нет файла certs/ca.pem (сначала go run ./task4/certgen):", err)
			return
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(caPEM)
		cfg.RootCAs = pool
	}
	if !*noCert {
		cert, err := tls.LoadX509KeyPair("certs/client.pem", "certs/client.key")
		if err != nil {
			fmt.Println("Нет клиентского сертификата (сначала go run ./task4/certgen):", err)
			return
		}
		cfg.Certificates = []tls.Certificate{cert}
	}

	conn, err := tls.Dial("tcp", "localhost:9443", cfg)
	if err != nil {
		fmt.Println("Не удалось установить защищённое соединение:", err)
		return
	}
	defer conn.Close()

	state := conn.ConnectionState()
	fmt.Printf("Соединение установлено: %s, сертификат сервера «%s» проверен\n", tls.VersionName(state.Version), state.PeerCertificates[0].Subject.CommonName)

	fmt.Print("Введите сообщение: ")
	text, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	fmt.Fprintln(conn, strings.TrimSpace(text))

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		fmt.Println("Сервер закрыл соединение:", err)
		return
	}
	fmt.Println("Ответ сервера:", strings.TrimSpace(reply))
}
