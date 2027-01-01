package api

import (
	"log"
	"net/http"

	"planner/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		log.Printf("Failed to get tasks: %v", err)
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string][]db.Task{"tasks": tasks})
}
