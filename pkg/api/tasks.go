package api

import (
	"net/http"

	"planner/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string][]db.Task{"tasks": tasks})
}
