package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"planner/pkg/db"
)

func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(dateFormat)
	if task.Date == "" {
		task.Date = today
	}
	if _, err := time.Parse(dateFormat, task.Date); err != nil {
		return errors.New("Wrong date")
	}
	next := today
	if task.Repeat != "" {
		var err error
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	if task.Date < today {
		task.Date = next
	}
	return nil
}

func readTask(r *http.Request) (db.Task, error) {
	var task db.Task

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return task, errors.New("Failed to read request body")
	}
	if err := json.Unmarshal(body, &task); err != nil {
		return task, errors.New("Wrong JSON")
	}
	if strings.TrimSpace(task.Title) == "" {
		return task, errors.New("Wrong task title")
	}

	err = checkDate(&task)
	return task, err
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := readTask(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("Failed to add task: %v", err)
		writeError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": strconv.FormatInt(id, 10)})
}
