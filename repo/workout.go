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
	rows, err := r.Db.QueryContext(ctx, `SELECT workout_id, title, trainer_id, start_time, seats
	FROM workouts WHERE start_time > NOW() AT TIME ZONE 'Europe/Moscow' ORDER BY start_time`)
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

func (r *Repo) WorkoutGet(ctx context.Context, id int) (*domain.Workout, error) {
	var w domain.Workout
	err := r.Db.QueryRowContext(
		ctx,
		"SELECT workout_id, title, trainer_id, start_time, seats FROM workouts WHERE workout_id = $1",
		id,
	).Scan(&w.WorkoutId, &w.Title, &w.TrainerId, &w.StartTime, &w.Seats)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *Repo) WorkoutUpdate(ctx context.Context, w *domain.Workout) error {
	_, err := r.Db.ExecContext(
		ctx,
		"UPDATE workouts SET title = $1, trainer_id = $2, start_time = $3, seats = $4 WHERE workout_id = $5",
		w.Title,
		w.TrainerId,
		w.StartTime,
		w.Seats,
		w.WorkoutId,
	)
	return err
}

func (r *Repo) WorkoutDelete(ctx context.Context, id int) error {
	_, err := r.Db.ExecContext(
		ctx,
		"DELETE FROM workouts WHERE workout_id = $1",
		id,
	)
	return err
}
