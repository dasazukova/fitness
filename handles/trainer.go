package handles

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"fitness/domain"
)

func (h *Handler) TrainerList(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.TrainerList(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	header(w, r)
	fmt.Fprint(w, "<h1>Тренеры</h1>")
	admin := isAdmin(r)
	for _, t := range list {
		fmt.Fprintf(w, `<div class="card">%s (%s)`, html.EscapeString(t.TrainerName), html.EscapeString(t.Specialty))
		if admin {
			fmt.Fprintf(w, ` <a href="/trainers/%d/edit">Изменить</a>
			<form method="POST" action="/trainers/%d/delete" style="display:inline">
			<button type="submit">Удалить</button></form>`, t.TrainerId, t.TrainerId)
		}
		fmt.Fprint(w, "</div>")
	}
	if admin {
		fmt.Fprint(w, `<p><a href="/trainers/new">Добавить тренера</a></p>`)
	}
}

func (h *Handler) TrainerForm(w http.ResponseWriter, r *http.Request) {
	header(w, r)
	fmt.Fprint(w, `<h1>Новый тренер</h1>
	<form method="POST" action="/trainers/new">
	<p>Имя: <input name="trainername"></p>
	<p>Специализация: <input name="specialty"></p>
	<button type="submit">Создать</button>
	</form>`)
}

func (h *Handler) TrainerCreate(w http.ResponseWriter, r *http.Request) {
	t := domain.Trainer{
		TrainerName: r.FormValue("trainername"),
		Specialty:   r.FormValue("specialty"),
	}
	if strings.TrimSpace(t.TrainerName) == "" || strings.TrimSpace(t.Specialty) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := h.repo.TrainerCreate(r.Context(), &t)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/trainers", http.StatusSeeOther)
}

func (h *Handler) TrainerDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.TrainerDelete(r.Context(), id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/trainers", http.StatusSeeOther)
}

func (h *Handler) TrainerEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	t, err := h.repo.TrainerGet(r.Context(), id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	header(w, r)
	fmt.Fprintf(w, `<h1>Изменить тренера</h1>
	<form method="POST" action="/trainers/%d/edit">
	<p>Имя: <input name="trainerName" value="%s"></p>
	<p>Специализация: <input name="specialty" value="%s"></p>
	<button type="submit">Сохранить</button>
	</form>`, t.TrainerId, html.EscapeString(t.TrainerName), html.EscapeString(t.Specialty))
}

func (h *Handler) TrainerUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	t := domain.Trainer{
		TrainerId:   id,
		TrainerName: r.FormValue("trainerName"),
		Specialty:   r.FormValue("specialty"),
	}
	if strings.TrimSpace(t.TrainerName) == "" || strings.TrimSpace(t.Specialty) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.TrainerUpdate(r.Context(), &t)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/trainers", http.StatusSeeOther)
}
