package domain

import "time"

type Workout struct {
	WorkoutId int
	Title     string
	TrainerId int
	StartTime time.Time
	Seats     int
}
