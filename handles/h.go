package handles

import (
	"fitness/repo"
)

type Handler struct {
	repo *repo.Repo
}

func New(repo *repo.Repo) *Handler {
	return &Handler{
		repo: repo,
	}
}
