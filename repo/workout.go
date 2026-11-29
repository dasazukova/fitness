package repo

import (
	"context"

	"fitness/domain"
)

func (r *Repo) WorkoutCreate(ctx context.Context, w *domain.Workout) error {
	err := r.Db.QueryRowContext(
		ctx,
		"INSERT INTO workouts (title, trainer_id, start_time, seats) VALUES ($1, $2, $3, $4) RETURNING workout_id",
		w.Title,
		w.TrainerId,
		w.StartTime,
		w.Seats,
	).Scan(&w.WorkoutId)
	return err
}