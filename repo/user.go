package repo

import (
	"context"

	"fitness/domain"
)

func (r *Repo) UserCreate(ctx context.Context, u *domain.User) error {
	err := r.Db.QueryRowContext(
		ctx,
		"INSERT INTO users (login, password_hash, user_name, role) VALUES ($1, $2, $3, $4) RETURNING user_id",
		u.Login,
		u.PasswordHash,
		u.UserName,
		u.Role,
	).Scan(&u.UserId)
	return err
}

func (r *Repo) UserGetByLogin(ctx context.Context, login string) (*domain.User, error) {
	var u domain.User
	err := r.Db.QueryRowContext(
		ctx,
		"SELECT user_id, login, password_hash, user_name, role FROM users WHERE login = $1",
		login,
	).Scan(&u.UserId, &u.Login, &u.PasswordHash, &u.UserName, &u.Role)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
