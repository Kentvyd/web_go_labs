# Лабораторная работа 10

## Задания
1. Хэширование: утилита с выбором MD5, SHA-256, SHA-512 и проверкой целостности данных.
2. Симметричное шифрование AES: шифрование и расшифровка строки по секретному ключу.
3. Асимметричное шифрование и цифровая подпись (RSA): пара ключей в файлах, подпись и проверка, обмен подписанными сообщениями.
4. Защищённый канал (TLS): TCP-сервер и клиент из лабораторной 7 по TLS, проверка сертификатов и взаимная аутентификация.
5. Защита REST API токенами JWT: защищённые маршруты и роли (admin, user).
6. Защита от CSRF и управление сессиями.

## Структура
Каждое задание — отдельная программа (task1...task6). В task4 три программы: certgen, server, client.
Внешних зависимостей нет: всё из стандартной библиотеки Go.
В task1, task2, task3, task5, task6 есть тесты (файлы main_test.go).

## Запуск (из папки lab10)
go run ./task1        меню: хэш строки, проверка целостности
go run ./task2        меню: зашифровать, расшифровать
go run ./task3        демонстрация подписи (можно свой текст: go run ./task3 Мой текст)
go run ./task4/certgen   один раз: создаёт сертификаты в папке certs
go run ./task4/server    терминал 1
go run ./task4/client    терминал 2 (флаги: -nocert, -noca — показывают отказ)
go run ./task5        сервер JWT, порт 8080 (admin/admin123, user/user123)
go run ./task6        сервер с сессиями и CSRF, порт 8080

Серверы task5 и task6 используют один порт 8080 — запускайте по очереди (Ctrl+C).
Все тесты сразу: go test ./...   (подробно: go test -v ./task5)
Папки keys и certs содержат секретные ключи и в репозиторий не попадают (.gitignore).

## Как проверить
Серверы после запуска молчат и ждут запросов. Во втором терминале (PowerShell, папка lab10):

    [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
    $api = "http://localhost:8080"
    $ct  = "Content-Type: application/json"

Задание 5 (JWT):
    curl.exe -s -w "[HTTP %{http_code}]\n" "$api/public/info"
    curl.exe -s -w "[HTTP %{http_code}]\n" "$api/api/profile"
    $token = (curl.exe -s -X POST "$api/login" -H $ct --data-binary "@examples/login_user.json" | ConvertFrom-Json).token
    curl.exe -s -w "[HTTP %{http_code}]\n" "$api/api/profile" -H "Authorization: Bearer $token"
    curl.exe -s -w "[HTTP %{http_code}]\n" "$api/api/profile" -H "Authorization: Bearer ${token}x"
    curl.exe -s -w "[HTTP %{http_code}]\n" "$api/api/admin/users" -H "Authorization: Bearer $token"
    $admin = (curl.exe -s -X POST "$api/login" -H $ct --data-binary "@examples/login_admin.json" | ConvertFrom-Json).token
    curl.exe -s -w "[HTTP %{http_code}]\n" "$api/api/admin/users" -H "Authorization: Bearer $admin"

Задание 6 (сессии и CSRF; cookie хранятся в файле cookies.txt):
    curl.exe -s -c cookies.txt -w "[HTTP %{http_code}]\n" -X POST "$api/login" -H $ct --data-binary "@examples/login_user.json"
    $csrf = (curl.exe -s -b cookies.txt "$api/api/me" | ConvertFrom-Json).csrf_token
    curl.exe -s -b cookies.txt -w "[HTTP %{http_code}]\n" -X POST "$api/api/notes" -H $ct --data-binary "@examples/note.json"
    curl.exe -s -b cookies.txt -w "[HTTP %{http_code}]\n" -X POST "$api/api/notes" -H $ct -H "X-CSRF-Token: $csrf" --data-binary "@examples/note.json"
    curl.exe -s -b cookies.txt -w "[HTTP %{http_code}]\n" "$api/api/notes"
    curl.exe -s -b cookies.txt -w "[HTTP %{http_code}]\n" -X POST "$api/logout" -H "X-CSRF-Token: $csrf"
    curl.exe -s -b cookies.txt -w "[HTTP %{http_code}]\n" "$api/api/notes"
Первый POST (без токена) должен получить 403, второй (с токеном) — 201.

Задание 4 (TLS):
    go run ./task4/certgen
    go run ./task4/server          (терминал 1)
    go run ./task4/client          (терминал 2: обычное подключение)
    go run ./task4/client -nocert  (сервер отклоняет клиента без сертификата)
    go run ./task4/client -noca    (клиент отклоняет сервер, которому не доверяет)

## Проверка сборки и тестов

```sh
go test ./...
```

Учебные учётные записи и упрощённое получение ключей не предназначены для реальных сервисов. Сертификаты и ключи создаются локально.
