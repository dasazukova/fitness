package handles

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"time"

	"fitness/middle"
	"fitness/repo"
)

func (h *Handler) Book(w http.ResponseWriter, r *http.Request) {
	userId, err := middle.UserIdFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	workoutId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.BookingCreate(r.Context(), userId, workoutId)
		if errors.Is(err, repo.ErrNoSeats) {
		header(w, r)
		fmt.Fprint(w, `<h1>Запись невозможна</h1>
		<p>Мест нет или тренировка уже прошла.</p>
		<p><a href="/workouts">К списку тренировок</a></p>`)
		return
	}
	if err != nil {
		header(w, r)
		fmt.Fprint(w, `<h1>Вы уже записаны</h1>
		<p>Вы уже записаны на эту тренировку.</p>
		<p><a href="/my">Мои записи</a></p>`)
		return
	}
	http.Redirect(w, r, "/my", http.StatusSeeOther)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	userId, err := middle.UserIdFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	workoutId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.repo.BookingDelete(r.Context(), userId, workoutId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/my", http.StatusSeeOther)
}

func (h *Handler) MyBookings(w http.ResponseWriter, r *http.Request) {
	userId, err := middle.UserIdFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	list, err := h.repo.BookingListByUser(r.Context(), userId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	header(w, r)
	fmt.Fprint(w, "<h1>Мои записи</h1>")
	now := time.Now()
	local := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.UTC)
	for _, wk := range list {
		if wk.StartTime.After(local) {
			fmt.Fprintf(w, `<p>%s, %s
			<form method="POST" action="/workouts/%d/cancel" style="display:inline">
			<button type="submit">Отменить запись</button>
			</form></p>`, html.EscapeString(wk.Title), wk.StartTime.Format("02.01.2006 15:04"), wk.WorkoutId)
		} else {
			fmt.Fprintf(w, "<p>%s, %s (прошла)</p>",
				html.EscapeString(wk.Title), wk.StartTime.Format("02.01.2006 15:04"))
		}
	}
	fmt.Fprint(w, `<p><a href="/workouts">К списку тренировок</a></p>`)
}
