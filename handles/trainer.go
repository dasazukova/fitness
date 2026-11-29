package handles

import (
	"fmt"
	"net/http"

	"fitness/domain"
)

func (h *Handler) TrainerList(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.TrainerList(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	for _, t := range list {
		fmt.Fprintf(w, "%d. %s (%s)\n", t.TrainerId, t.TrainerName, t.Specialty)
	}
}

func (h *Handler) TrainerForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
		Specialty: r.FormValue("specialty"),
	}
	err := h.repo.TrainerCreate(r.Context(), &t)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/trainers", http.StatusSeeOther)
}