package handles

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fitness/domain"
	"fitness/middle"
)

func (h *Handler) WorkoutList(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.WorkoutList(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	header(w, r)
	fmt.Fprint(w, "<h1>Тренировки</h1>")
	admin := isAdmin(r)
	_, role := middle.CurrentUser(r)
	trainers, _ := h.repo.TrainerList(r.Context())
	names := map[int]string{}
	for _, t := range trainers {
		names[t.TrainerId] = t.TrainerName
	}
	for _, wk := range list {
		fmt.Fprintf(w, `<div class="card"><b>%s</b>, тренер: %s, %s, мест: %d`,
			html.EscapeString(wk.Title), html.EscapeString(names[wk.TrainerId]),
			wk.StartTime.Format("02.01.2006 15:04"), wk.Seats)
		if role != "" {
			fmt.Fprintf(w, ` <form method="POST" action="/workouts/%d/book" style="display:inline">
			<button type="submit">Записаться</button></form>`, wk.WorkoutId)
		}
		if admin {
			fmt.Fprintf(w, ` <a href="/workouts/%d/edit">Изменить</a>
			<form method="POST" action="/workouts/%d/delete" style="display:inline">
			<button type="submit">Удалить</button></form>`, wk.WorkoutId, wk.WorkoutId)
		}
		fmt.Fprint(w, "</div>")
	}
	if admin {
		fmt.Fprint(w, `<p><a href="/workouts/new">Добавить тренировку</a></p>`)
	}
}

func (h *Handler) WorkoutForm(w http.ResponseWriter, r *http.Request) {
	header(w, r)
	fmt.Fprintf(w, `<h1>Новая тренировка</h1>
    <form method="POST" action="/workouts/new">
	<p>Название: <input name="title"></p>
	<p>Тренер: %s</p>
	<p>Начало: <input name="startTime" type="datetime-local"></p>
	<p>Мест: <input name="seats" type="number"></p>
	<button type="submit">Создать</button>
	</form>`, h.trainerSelect(r, 0))
}

func (h *Handler) WorkoutCreate(w http.ResponseWriter, r *http.Request) {
	trainerId, err := strconv.Atoi(r.FormValue("trainerId"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	seats, err := strconv.Atoi(r.FormValue("seats"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	start, err := time.ParseInLocation("2006-01-02T15:04", r.FormValue("startTime"), time.Local)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	wk := domain.Workout{
		Title:     r.FormValue("title"),
		TrainerId: trainerId,
		StartTime: start,
		Seats:     seats,
	}
	if strings.TrimSpace(wk.Title) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.WorkoutCreate(r.Context(), &wk)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/workouts", http.StatusSeeOther)
}

func (h *Handler) WorkoutDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.WorkoutDelete(r.Context(), id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/workouts", http.StatusSeeOther)
}

func (h *Handler) WorkoutEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	wk, err := h.repo.WorkoutGet(r.Context(), id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	header(w, r)
	fmt.Fprintf(w, `<h1>Изменить тренировку</h1>
	<form method="POST" action="/workouts/%d/edit">
	<p>Название: <input name="title" value="%s"></p>
	<p>Тренер: %s</p>
	<p>Начало: <input name="startTime" type="datetime-local" value="%s"></p>
	<p>Мест: <input name="seats" type="number" value="%d"></p>
	<button type="submit">Сохранить</button>
	</form>`, wk.WorkoutId, html.EscapeString(wk.Title), h.trainerSelect(r, wk.TrainerId),
		wk.StartTime.Format("2006-01-02T15:04"), wk.Seats)
}

func (h *Handler) WorkoutUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	trainerId, err := strconv.Atoi(r.FormValue("trainerId"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	seats, err := strconv.Atoi(r.FormValue("seats"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	start, err := time.ParseInLocation("2006-01-02T15:04", r.FormValue("startTime"), time.Local)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	wk := domain.Workout{
		WorkoutId: id,
		Title:     r.FormValue("title"),
		TrainerId: trainerId,
		StartTime: start,
		Seats:     seats,
	}
	if strings.TrimSpace(wk.Title) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.WorkoutUpdate(r.Context(), &wk)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/workouts", http.StatusSeeOther)
}

func (h *Handler) trainerSelect(r *http.Request, selected int) string {
	list, err := h.repo.TrainerList(r.Context())
	if err != nil {
		return ""
	}
	s := `<select name="trainerId">`
	for _, t := range list {
		mark := ""
		if t.TrainerId == selected {
			mark = " selected"
		}
		s += fmt.Sprintf(`<option value="%d"%s>%s</option>`,
			t.TrainerId, mark, html.EscapeString(t.TrainerName))
	}
	return s + `</select>`
}
