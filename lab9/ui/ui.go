package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"lab9/client"
)

type App struct {
	Client      *client.Client
	In          *bufio.Scanner
	Out         io.Writer
	AuthEnabled bool
	Login       func(username, password string) error
	Logout      func() error
}

// ask считывает строку после приглашения.
func (a *App) ask(prompt string) (string, bool) {
	fmt.Fprint(a.Out, prompt)
	if !a.In.Scan() {
		return "", false
	}
	return strings.TrimSpace(a.In.Text()), true
}

// askInt считывает целое число.
func (a *App) askInt(prompt string) (int, bool) {
	text, ok := a.ask(prompt)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		fmt.Fprintln(a.Out, "Нужно ввести целое число.")
		return 0, false
	}
	return n, true
}

// askOptInt считывает необязательное целое число.
func (a *App) askOptInt(prompt string) (int, bool) {
	text, ok := a.ask(prompt)
	if !ok {
		return 0, false
	}
	if text == "" {
		return 0, true
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		fmt.Fprintln(a.Out, "Нужно ввести целое число.")
		return 0, false
	}
	return n, true
}

// message формирует сообщение об ошибке.
func message(err error) string {
	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Message
	}
	return err.Error()
}

// fail выводит понятное сообщение об ошибке.
func (a *App) fail(err error) {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		fmt.Fprintln(a.Out, "Ошибка:", err)
		return
	}
	switch apiErr.Status {
	case 401:
		if a.AuthEnabled {
			fmt.Fprintln(a.Out, "Нужна авторизация: выберите пункт 7 и войдите в аккаунт.")
		} else {
			fmt.Fprintln(a.Out, "Сервер требует авторизацию. Используйте клиент из задания 4.")
		}
	case 404:
		fmt.Fprintln(a.Out, "Не найдено:", apiErr.Message)
	default:
		fmt.Fprintf(a.Out, "Сервер отклонил запрос (код %d): %s\n", apiErr.Status, apiErr.Message)
	}
}

// printMenu выводит пункты меню.
func (a *App) printMenu() {
	fmt.Fprintln(a.Out, "\n=== Управление пользователями ===")
	fmt.Fprintln(a.Out, "1. Показать список")
	fmt.Fprintln(a.Out, "2. Найти по id")
	fmt.Fprintln(a.Out, "3. Добавить")
	fmt.Fprintln(a.Out, "4. Обновить")
	fmt.Fprintln(a.Out, "5. Удалить")
	if a.AuthEnabled {
		fmt.Fprintln(a.Out, "6. Выйти из аккаунта")
		fmt.Fprintln(a.Out, "7. Войти под другим именем")
	}
	fmt.Fprintln(a.Out, "0. Выход")
}

// Run запускает цикл консольного меню.
func (a *App) Run() {
	for {
		a.printMenu()
		choice, ok := a.ask("Выберите действие: ")
		if !ok {
			return
		}
		switch choice {
		case "1":
			a.list()
		case "2":
			a.show()
		case "3":
			a.add()
		case "4":
			a.update()
		case "5":
			a.remove()
		case "6":
			if a.AuthEnabled {
				a.signOut()
			} else {
				fmt.Fprintln(a.Out, "Неизвестная команда.")
			}
		case "7":
			if a.AuthEnabled {
				a.SignIn()
			} else {
				fmt.Fprintln(a.Out, "Неизвестная команда.")
			}
		case "0":
			fmt.Fprintln(a.Out, "До свидания!")
			return
		default:
			fmt.Fprintln(a.Out, "Неизвестная команда.")
		}
	}
}

// list выводит список пользователей с фильтрами.
func (a *App) list() {
	var q client.ListQuery
	name, ok := a.ask("Фильтр по имени (Enter — без фильтра): ")
	if !ok {
		return
	}
	q.Name = name
	var good bool
	if q.MinAge, good = a.askOptInt("Минимальный возраст (Enter — без фильтра): "); !good {
		return
	}
	if q.MaxAge, good = a.askOptInt("Максимальный возраст (Enter — без фильтра): "); !good {
		return
	}
	if q.Page, good = a.askOptInt("Страница (Enter — первая): "); !good {
		return
	}

	resp, err := a.Client.List(q)
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Fprintln(a.Out, client.FormatList(resp))
}

// show выводит сведения об одном пользователе.
func (a *App) show() {
	id, ok := a.askInt("id пользователя: ")
	if !ok {
		return
	}
	u, err := a.Client.Get(id)
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Fprintln(a.Out, client.FormatUser(u))
}

// add считывает данные и создаёт пользователя.
func (a *App) add() {
	name, ok := a.ask("Имя: ")
	if !ok {
		return
	}
	email, ok := a.ask("Email: ")
	if !ok {
		return
	}
	age, ok := a.askInt("Возраст: ")
	if !ok {
		return
	}

	created, err := a.Client.Create(client.User{Name: name, Email: email, Age: age})
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Fprintln(a.Out, "Пользователь создан:", client.FormatUser(created))
}

// update считывает новые данные и обновляет пользователя.
func (a *App) update() {
	id, ok := a.askInt("id пользователя: ")
	if !ok {
		return
	}
	current, err := a.Client.Get(id)
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Fprintln(a.Out, "Текущие данные:", client.FormatUser(current))

	name, ok := a.ask(fmt.Sprintf("Имя [%s]: ", current.Name))
	if !ok {
		return
	}
	if name == "" {
		name = current.Name
	}
	email, ok := a.ask(fmt.Sprintf("Email [%s]: ", current.Email))
	if !ok {
		return
	}
	if email == "" {
		email = current.Email
	}
	ageText, ok := a.ask(fmt.Sprintf("Возраст [%d]: ", current.Age))
	if !ok {
		return
	}
	age := current.Age
	if ageText != "" {
		n, err := strconv.Atoi(ageText)
		if err != nil {
			fmt.Fprintln(a.Out, "Нужно ввести целое число.")
			return
		}
		age = n
	}

	updated, err := a.Client.Update(id, client.User{Name: name, Email: email, Age: age})
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Fprintln(a.Out, "Пользователь обновлён:", client.FormatUser(updated))
}

// remove удаляет пользователя после подтверждения.
func (a *App) remove() {
	id, ok := a.askInt("id пользователя: ")
	if !ok {
		return
	}
	answer, ok := a.ask(fmt.Sprintf("Удалить пользователя %d? (y/n): ", id))
	if !ok {
		return
	}
	if answer != "y" && answer != "д" {
		fmt.Fprintln(a.Out, "Отменено.")
		return
	}
	if err := a.Client.Delete(id); err != nil {
		a.fail(err)
		return
	}
	fmt.Fprintln(a.Out, "Пользователь удалён.")
}

// SignIn считывает учётные данные и выполняет вход.
func (a *App) SignIn() bool {
	username, ok := a.ask("Логин (Enter — отмена): ")
	if !ok || username == "" {
		return false
	}
	password, ok := a.ask("Пароль: ")
	if !ok {
		return false
	}
	if err := a.Login(username, password); err != nil {
		fmt.Fprintln(a.Out, "Не удалось войти:", message(err))
		return false
	}
	fmt.Fprintln(a.Out, "Вход выполнен.")
	return true
}

// signOut завершает сессию пользователя.
func (a *App) signOut() {
	if a.Logout != nil {
		if err := a.Logout(); err != nil {
			a.fail(err)
			return
		}
	}
	fmt.Fprintln(a.Out, "Вы вышли из аккаунта.")
}
