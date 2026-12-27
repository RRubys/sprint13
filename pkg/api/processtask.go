package api

import (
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
		writeError(w, err)
		return
	}
	writeJSON(w, task)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := readTask(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err = db.UpdateTask(&task); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if err := db.DeleteTask(id); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, struct{}{})
}

func doneHandler(w http.ResponseWriter, r *http.Request) {
	task, err := findTask(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if task.Repeat == "" {
		err = db.DeleteTask(task.ID)
	} else {
		var next string
		next, err = NextDate(time.Now(), task.Date, task.Repeat)
		if err == nil {
			err = db.UpdateDate(next, task)
		}
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, struct{}{})
}
