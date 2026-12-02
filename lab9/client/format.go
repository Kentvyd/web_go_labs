package client

import (
	"fmt"
	"strings"
)

// FormatUser форматирует сведения о пользователе.
func FormatUser(u User) string {
	return fmt.Sprintf("[%d] %s, %s, возраст %d", u.ID, u.Name, u.Email, u.Age)
}

// FormatTable форматирует таблицу пользователей.
func FormatTable(users []User) string {
	if len(users) == 0 {
		return "(пусто)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%-4s %-20s %-28s %s\n", "ID", "Имя", "Email", "Возраст")
	b.WriteString(strings.Repeat("-", 62) + "\n")
	for _, u := range users {
		fmt.Fprintf(&b, "%-4d %-20s %-28s %d\n", u.ID, u.Name, u.Email, u.Age)
	}
	return strings.TrimRight(b.String(), "\n")
}

// FormatList форматирует страницу списка пользователей.
func FormatList(r ListResponse) string {
	return FormatTable(r.Data) + fmt.Sprintf("\nСтраница %d, на странице записей: %d, всего найдено: %d", r.Page, len(r.Data), r.Total)
}
