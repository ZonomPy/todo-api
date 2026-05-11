package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"todo-api/models"
	"todo-api/repository"

	"github.com/go-chi/chi/v5"
)

func CreateTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var task models.Task
		err := json.NewDecoder(r.Body).Decode(&task)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		res, err := repository.CreateTask(db, task)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(res)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}

	}
}

func UpdateTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		strId := chi.URLParam(r, "id")
		id, err := strconv.Atoi(strId)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		var updateTask models.Task
		err = json.NewDecoder(r.Body).Decode(&updateTask)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		res, err := repository.UpdateTask(db, updateTask, id)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(res)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}

	}
}

func DeleteTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		strId := chi.URLParam(r, "id")
		id, err := strconv.Atoi(strId)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		err = repository.DeleteTask(db, id)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
func GetTaskbyIdHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		strId := chi.URLParam(r, "id")
		id, err := strconv.Atoi(strId)
		if err != nil {
			http.Error(w, "Bad id", http.StatusBadRequest)
			return
		}
		res, err := repository.GetTaskbyId(db, id)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(res)
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}
	}
}
func GetTasksHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		strSearch := r.URL.Query().Get("search")
		strDone := r.URL.Query().Get("done")
		strLimit := r.URL.Query().Get("limit")
		limit := 10

		if strLimit != "" {
			parsedLimit, err := strconv.Atoi(strLimit)
			if err != nil {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}

			limit = parsedLimit
		}
		strOffset := r.URL.Query().Get("offset")
		offset := 0
		if strOffset != "" {
			parsedOffset, err := strconv.Atoi(strOffset)
			if err != nil {
				http.Error(w, "invalid offset", http.StatusBadRequest)
				return
			}
			offset = parsedOffset
		}

		filter := models.TaskFilter{
			Search: strSearch,
			Done:   strDone,
			Limit:  limit,
			Offset: offset}

		var result []models.Task
		var err error
		if strSearch != "" {
			result, err = repository.GetTasks(db, filter)

		} else if strSearch == "" {
			result, err = repository.GetAllTasks(db, filter)
		}
		if err != nil {
			http.Error(w, "Internal server", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(result)
		if err != nil {
			http.Error(w, "Interal server", http.StatusInternalServerError)
			return
		}

	}
}
