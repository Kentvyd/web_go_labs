# Лабораторная работа 7

## Задания

1. TCP-сервер.
2. TCP-клиент.
3. Сервер для нескольких клиентов.
4. HTTP-сервер с GET и POST.
5. Маршруты и middleware.
6. Чат на WebSocket.

## Запуск

Из папки `lab7`:

```sh
go mod download
```

Задания 1 и 3 — серверы на порту 9000. Например, запускаем сервер:

```sh
go run ./task1
```

В другом терминале запускаем клиент:

```sh
go run ./task2
```

Для заданий 4–6 запускаем нужную программу отдельно:

```sh
go run ./task4
```

В задании 4 можно проверить запросы из PowerShell:

```powershell
curl.exe http://localhost:8080/hello
Invoke-RestMethod -Uri http://localhost:8080/data -Method Post -ContentType "application/json" -Body '{"name":"Ivan","age":20}'
```

Для чата:

```sh
go run ./task6
```

Открываем http://localhost:8080 в двух вкладках. Серверы на одном порту запускаем по очереди (Ctrl+C для остановки).

## Проверка

```sh
go test ./...
```
