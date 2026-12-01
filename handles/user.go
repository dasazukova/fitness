package handles

import (
	"fmt"
	"net/http"

	"fitness/domain"
	"fitness/middle"
	"fitness/secret"
)

func (h *Handler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	_, err := middle.UserIdFromRequest(r)
	if err == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	header(w, r)
	fmt.Fprint(w, `<h1>Регистрация</h1>
	<form method="POST" action="/register">
	<p>Логин: <input name="login"></p>
	<p>Имя: <input name="userName"></p>
	<p>Пароль: <input name="password" type="password"></p>
	<button type="submit">Зарегистрироваться</button>
	</form>`)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	login := r.FormValue("login")
	password := r.FormValue("password")
	if login == "" || password == "" || len(password) > 72 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	hash, err := secret.HashPassword(password)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	u := domain.User{
		Login:        login,
		PasswordHash: hash,
		UserName:     r.FormValue("userName"),
		Role:         "client",
	}
	err = h.repo.UserCreate(r.Context(), &u)
	if err != nil {
		w.WriteHeader(http.StatusConflict)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) LoginForm(w http.ResponseWriter, r *http.Request) {
	_, err := middle.UserIdFromRequest(r)
	if err == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	header(w, r)
	fmt.Fprint(w, `<h1>Вход</h1>
	<form method="POST" action="/login">
	<p>Логин: <input name="login"></p>
	<p>Пароль: <input name="password" type="password"></p>
	<button type="submit">Войти</button>
	</form>`)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	u, err := h.repo.UserGetByLogin(r.Context(), r.FormValue("login"))
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if !secret.CheckPassword(u.PasswordHash, r.FormValue("password")) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	token, err := secret.IssueToken(u.UserId, u.Role)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
