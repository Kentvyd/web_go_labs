# Лабораторная работа 7

## Задания

1. TCP-сервер.
2. TCP-клиент.
3. Сервер для нескольких клиентов.
4. HTTP-сервер с GET и POST.
5. Маршруты и middleware.
6. Чат на WebSocket.

## Запуск

Все команды выполняются из папки `lab7`, в том числе во втором терминале.

```sh
go mod download
```

Задание 1 — TCP-сервер. В первом терминале:

```sh
go run ./task1
```

Задание 2 — TCP-клиент. Во втором терминале:

```sh
go run ./task2
```

Для задания 3 остановите сервер задания 1 (Ctrl+C) и запустите:

```sh
go run ./task3
```

Для проверки снова запустите `go run ./task2` в другом терминале.

Задание 4 — HTTP-сервер:

```sh
go run ./task4
```

Проверка HTTP-запросов в другом терминале PowerShell:

```powershell
curl.exe http://localhost:8080/hello
Invoke-RestMethod -Uri http://localhost:8080/data -Method Post -ContentType "application/json" -Body '{"name":"Ivan","age":20}'
```

Задание 5 — HTTP-сервер с middleware. Остановите сервер задания 4 и запустите:

```sh
go run ./task5
```

В другом терминале: `curl.exe http://localhost:8080/time`.

Задание 6 — чат. Остановите сервер задания 5 и запустите:

```sh
go run ./task6
```

Откройте http://localhost:8080 в двух вкладках браузера и отправьте сообщение. Серверы на одном порту запускаем по очереди (Ctrl+C для остановки).

## Проверка сборки

Из папки лабораторной:

```sh
go test ./...
```
