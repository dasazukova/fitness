package repo

import (
	"context"
	"errors"

	"fitness/domain"
)

var ErrNoSeats = errors.New("Запись невозможна: мест нет или тренировка уже прошла")

func (r *Repo) BookingCreate(ctx context.Context, userId int, workoutId int) error {
	res, err := r.Db.ExecContext(
		ctx,
		`INSERT INTO bookings (user_id, workout_id) SELECT $1, $2
		WHERE (SELECT start_time FROM workouts WHERE workout_id = $2) > 
		NOW() AT TIME ZONE 'Europe/Moscow'
		AND (SELECT COUNT(*) FROM bookings WHERE workout_id = $2)
		< (SELECT seats FROM workouts WHERE workout_id = $2)`,
		userId,
		workoutId,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNoSeats
	}
	return nil
}

func (r *Repo) BookingDelete(ctx context.Context, userId int, workoutId int) error {
	_, err := r.Db.ExecContext(
		ctx,
		"DELETE FROM bookings WHERE user_id = $1 AND workout_id = $2",
		userId,
		workoutId,
	)
	return err
}

func (r *Repo) BookingListByUser(ctx context.Context, userId int) ([]domain.Workout, error) {
	rows, err := r.Db.QueryContext(
		ctx,
		`SELECT w.workout_id, w.title, w.trainer_id, w.start_time, w.seats 
		FROM workouts w JOIN bookings b ON b.workout_id = w.workout_id 
		WHERE b.user_id = $1 ORDER BY w.start_time`,
		userId,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Workout
	for rows.Next() {
		var wk domain.Workout
		err = rows.Scan(&wk.WorkoutId, &wk.Title, &wk.TrainerId, &wk.StartTime, &wk.Seats)
		if err != nil {
			return nil, err
		}
		list = append(list, wk)
	}
	return list, nil
}
