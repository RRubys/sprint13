package api

import (
	"encoding/json"
	"net/http"
)

func Init() {
	http.HandleFunc("GET /api/nextdate", nextDateHandler)
	http.HandleFunc("GET /api/tasks", tasksHandler)
	http.HandleFunc("GET /api/task", getTaskHandler)

	http.HandleFunc("POST /api/task", addTaskHandler)
	http.HandleFunc("POST /api/task/done", doneHandler)

	http.HandleFunc("PUT /api/task", editTaskHandler)

	http.HandleFunc("DELETE /api/task", deleteTaskHandler)
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, map[string]string{"error": err.Error()})
}
