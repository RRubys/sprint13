package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"planner/pkg/db"
)

func findTask(r *http.Request) (*db.Task, error) {
	id := r.URL.Query().Get("id")
	return db.GetTask(id)
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := findTask(r)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeError(w, http.StatusNotFound, "Task not found")
		} else {
			log.Printf("Failed to get task: %v", err)
			writeError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := readTask(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := db.UpdateTask(&task); err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeError(w, http.StatusNotFound, "Task not found")
		} else {
			log.Printf("Failed to update task: %v", err)
			writeError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeError(w, http.StatusNotFound, "Task not found")
		} else {
			log.Printf("Failed to delete task: %v", err)
			writeError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func doneHandler(w http.ResponseWriter, r *http.Request) {
	task, err := findTask(r)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeError(w, http.StatusNotFound, "Task not found")
		} else {
			log.Printf("Failed to get task: %v", err)
			writeError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(task.ID)
	} else {
		next, nextErr := NextDate(time.Now(), task.Date, task.Repeat)
		if nextErr != nil {
			log.Printf("Failed to calculate next date: %v", nextErr)
			writeError(w, http.StatusInternalServerError, "Internal error")
			return
		}
		err = db.UpdateDate(next, task)
	}
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeError(w, http.StatusNotFound, "Task not found")
		} else {
			log.Printf("Failed to mark task as done: %v", err)
			writeError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}
