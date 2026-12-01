package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"

	"fitness/handles"
	"fitness/middle"
	"fitness/repo"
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

	h := handles.New(rp)

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", home)
	mux.HandleFunc("/hello/{name}", hello)

	mux.HandleFunc("/trainers", h.TrainerList)
	mux.HandleFunc("GET /trainers/new", middle.RequireRole("admin", h.TrainerForm))
	mux.HandleFunc("POST /trainers/new", middle.RequireRole("admin", h.TrainerCreate))
	mux.HandleFunc("POST /trainers/{id}/delete", middle.RequireRole("admin", h.TrainerDelete))
	mux.HandleFunc("GET /trainers/{id}/edit", middle.RequireRole("admin", h.TrainerEditForm))
	mux.HandleFunc("POST /trainers/{id}/edit", middle.RequireRole("admin", h.TrainerUpdate))

	mux.HandleFunc("/workouts", h.WorkoutList)
	mux.HandleFunc("GET /workouts/new", middle.RequireRole("admin", h.WorkoutForm))
	mux.HandleFunc("POST /workouts/new", middle.RequireRole("admin", h.WorkoutCreate))
	mux.HandleFunc("POST /workouts/{id}/delete", middle.RequireRole("admin", h.WorkoutDelete))
	mux.HandleFunc("GET /workouts/{id}/edit", middle.RequireRole("admin", h.WorkoutEditForm))
	mux.HandleFunc("POST /workouts/{id}/edit", middle.RequireRole("admin", h.WorkoutUpdate))

	mux.HandleFunc("GET /register", h.RegisterForm)
	mux.HandleFunc("POST /register", h.Register)

	mux.HandleFunc("GET /login", h.LoginForm)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("GET /logout", h.Logout)

	mux.HandleFunc("POST /workouts/{id}/book", middle.RequireRole("client", h.Book))
	mux.HandleFunc("POST /workouts/{id}/cancel", middle.RequireRole("client", h.Cancel))
	mux.HandleFunc("GET /my", middle.RequireRole("client", h.MyBookings))

	srv := &http.Server{Addr: ":8080", Handler: mux}
	err = srv.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
