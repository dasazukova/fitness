package handles

import (
	"fmt"
	"net/http"
)

func header(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<nav>
	<a href="/trainers">Тренеры</a> |
	<a href="/workouts">Тренировки</a> |
	<a href="/my">Мои записи</a> |
	<a href="/login">Вход</a> |
	<a href="/register">Регистрация</a> |
	<a href="/logout">Выйти</a>
	</nav>
	<hr>`)
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	header(w)
	fmt.Fprint(w, "<h1>Добро пожаловать на страницу фитнес-центра!</h1>")
}