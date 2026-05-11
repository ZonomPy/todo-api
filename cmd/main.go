package main

import (
	"database/sql"
	"net/http"
	"os"
	"todo-api/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	r := chi.NewRouter()

	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		panic("DATABASE_URL is empty")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	r.Get("/tasks/{id}", handlers.GetTaskbyIdHandler(db))
	r.Get("/tasks", handlers.GetTasksHandler(db))
	r.Post("/tasks", handlers.CreateTaskHandler(db))
	r.Put("/tasks/{id}", handlers.UpdateTaskHandler(db))
	r.Delete("/tasks/{id}", handlers.DeleteTaskHandler(db))

	http.ListenAndServe(":8080", r)

}
