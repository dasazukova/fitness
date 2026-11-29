package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/joho/godotenv"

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

	t, err := rp.TrainerGet(context.Background(), 1)
	if err != nil {
		panic(err)
	}
	t.Specialty = "Пилатес"
	err = rp.TrainerUpdate(context.Background(), t)
	if err != nil {
		panic(err)
	}
	fmt.Println("Обновлено:", t.TrainerName, t.Specialty)

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", home)
	mux.HandleFunc("/hello/{name}", hello)

	srv := &http.Server{Addr: ":8080", Handler: mux}
	err = srv.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
