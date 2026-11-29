package main

import (
	"fmt"
	"net/http"
	"context"
	"time"

	"github.com/joho/godotenv"

	"fitness/repo"
	"fitness/domain"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Добро пожаловать на страницу фитнес-центра!\n")
}

func hello(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	fmt.Fprintf(w, "Привет, %s!\n", name)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	rp := repo.New()
	defer rp.Db.Close()
	fmt.Println("Подключение к базе прошло удачно")

	w := domain.Workout{
		Title: "Утренний пилатес",
		TrainerId: 1,
		StartTime: time.Now().Add(24 * time.Hour),
		Seats: 10,
	}
	err = rp.WorkoutCreate(context.Background(), &w)
	if err != nil {
		panic(err)
	}
	fmt.Println("Создана тренировка с номером:", w.WorkoutId)

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", home)
	mux.HandleFunc("/hello/{name}", hello)

	srv := &http.Server{Addr: ":8080", Handler: mux}
	err = srv.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
