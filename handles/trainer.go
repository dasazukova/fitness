package handles

import (
	"fmt"
	"net/http"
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