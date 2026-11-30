package handles

import (
	"fmt"
	"net/http"

	"fitness/domain"
	"fitness/secret"
)

func (h *Handler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
