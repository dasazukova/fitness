package middle

import (
	"net/http"
	"fmt"

	"fitness/secret"
)

func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		_, userRole, err := secret.ParseToken(cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if userRole != role && userRole != "admin" {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, "Доступ запрещён")
			return
		}
		next(w, r)
	}
}

func UserIdFromRequest(r *http.Request) (int, error) {
	cookie, err := r.Cookie("token")
	if err != nil {
		return 0, err
	}
	userId, _, err := secret.ParseToken(cookie.Value)
	return userId, err
}

func CurrentUser(r *http.Request) (int, string) {
	cookie, err := r.Cookie("token")
	if err != nil {
		return 0, ""
	}
	userId, role, err := secret.ParseToken(cookie.Value)
	if err != nil {
		return 0, ""
	}
	return userId, role
}