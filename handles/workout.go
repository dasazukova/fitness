package handles

import (
	"fmt"
	"net/http"
)

func (h *Handler) WorkoutList(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.WorkoutList(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<h1>Тренировки</h1>")
	for _, wk := range list {
		fmt.Fprintf(w, "<p>%d. %s, тренер №%d, %s, мест: %d</p>",
			wk.WorkoutId, wk.Title, wk.TrainerId, 
			wk.StartTime.Format("02.01.2006 15:04"), wk.Seats)
	}
}

