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

func (r *Repo) WorkoutList(ctx context.Context) ([]domain.Workout, error) {
	rows, err := r.Db.QueryContext(ctx, "SELECT workout_id, title, trainer_id, start_time, seats FROM workouts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Workout
	for rows.Next() {
		var w domain.Workout
		err = rows.Scan(&w.WorkoutId, &w.Title, &w.TrainerId, &w.StartTime, &w.Seats)
		if err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, nil
}