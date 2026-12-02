# Лабораторная работа 10

## Задания

1. Хэширование данных.
2. Шифрование AES.
3. RSA и цифровая подпись.
4. Сервер и клиент с TLS.
5. Авторизация с JWT.
6. Сессии и защита от CSRF.

## Запуск

Все команды выполняются из папки `lab10`, в том числе в дополнительных терминалах. Задания 1–3 запускаются по очереди:

```sh
go run ./task1
go run ./task2
go run ./task3
```

Для задания 4 сначала создаём сертификаты:

```sh
go run ./task4/certgen
```

В первом терминале запускаем сервер:

```sh
go run ./task4/server
```

Во втором терминале запускаем клиент:

```sh
go run ./task4/client
```

Проверка отказа в подключении (во втором терминале):

```sh
go run ./task4/client -nocert
go run ./task4/client -noca
```

Задания 5 и 6 запускаются по очереди:

```sh
go run ./task5
go run ./task6
```

Оба сервера используют порт 8080. Перед запуском задания 6 остановите сервер задания 5 (Ctrl+C). Логин и пароль: `admin / admin123` или `user / user123`.

## Примеры запросов

Запустите `go run ./task5` в первом терминале. В другом терминале PowerShell выполните:

```powershell
$token = (curl.exe -s -X POST http://localhost:8080/login -H "Content-Type: application/json" --data-binary "@examples/login_user.json" | ConvertFrom-Json).token
curl.exe http://localhost:8080/api/profile -H "Authorization: Bearer $token"
```

Остановите сервер задания 5 и запустите `go run ./task6`. В другом терминале PowerShell выполните:

```powershell
curl.exe -c cookies.txt -X POST http://localhost:8080/login -H "Content-Type: application/json" --data-binary "@examples/login_user.json"
$csrf = (curl.exe -s -b cookies.txt http://localhost:8080/api/me | ConvertFrom-Json).csrf_token
curl.exe -b cookies.txt -X POST http://localhost:8080/api/notes -H "Content-Type: application/json" -H "X-CSRF-Token: $csrf" --data-binary "@examples/note.json"
```

## Тесты

Из папки лабораторной:

```sh
go test ./...
```
