package handles

import (
	"fmt"
	"net/http"

	"fitness/middle"
)

func header(w http.ResponseWriter, r *http.Request) {
	_, role := middle.CurrentUser(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<link rel="stylesheet" href="/static/style.css">
	<nav>
	<a href="/">Главная</a>
	<a href="/trainers">Тренеры</a>
	<a href="/workouts">Тренировки</a>`)
	if role == "" {
		fmt.Fprint(w, ` <a href="/login">Вход</a>
		<a href="/register">Регистрация</a>`)
	} else {
		fmt.Fprint(w, ` <a href="/my">Мои записи</a>
		<a href="/logout">Выйти</a>`)
	}
	fmt.Fprint(w, `</nav>`)
}

func isAdmin(r *http.Request) bool {
	_, role := middle.CurrentUser(r)
	return role == "admin"
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	header(w, r)
	fmt.Fprint(w, "<h1>Добро пожаловать на страницу фитнес-центра!</h1>")
}
