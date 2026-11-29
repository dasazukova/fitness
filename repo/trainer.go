package repo

import (
	"context"

	"fitness/domain"
)

func (r *Repo) TrainerCreate(ctx context.Context, t *domain.Trainer) error {
	err := r.Db.QueryRowContext(
		ctx,
		"INSERT INTO trainers (trainer_name, specialty) VALUES ($1, $2) RETURNING trainer_id",
		t.TrainerName,
		t.Specialty,
	).Scan(&t.TrainerId)
	return err
}

func (r *Repo) TrainerList(ctx context.Context) ([]domain.Trainer, error) {
	rows, err := r.Db.QueryContext(ctx, "SELECT trainer_id, trainer_name, specialty FROM trainers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Trainer
	for rows.Next() {
		var t domain.Trainer
		err = rows.Scan(&t.TrainerId, &t.TrainerName, &t.Specialty)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, nil
}

func (r *Repo) TrainerGet(ctx context.Context, id int) (*domain.Trainer, error) {
	var t domain.Trainer
	err := r.Db.QueryRowContext(
		ctx,
		"SELECT trainer_id, trainer_name, specialty FROM trainers WHERE trainer_id = $1",
		id,
	).Scan(&t.TrainerId, &t.TrainerName, &t.Specialty)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repo) TrainerUpdate(ctx context.Context, t *domain.Trainer) error {
	_, err := r.Db.ExecContext(
		ctx,
		"UPDATE trainers SET trainer_name = $1, specialty = $2 WHERE trainer_id = $3",
		t.TrainerName,
		t.Specialty,
		t.TrainerId,
	)
	return err
}

func (r *Repo) TrainerDelete(ctx context.Context, id int) error {
	_, err := r.Db.ExecContext(
		ctx,
		"DELETE FROM trainers WHERE trainer_id = $1",
		id,
	)
	return err
}
