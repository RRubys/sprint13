package db

import (
	"database/sql"
	"errors"
)

var ErrTaskNotFound = errors.New("Task not found")

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(t *Task) (int64, error) {
	res, err := db.Exec("INSERT INTO scheduler(date, title, comment, repeat) VALUES(?, ?, ?, ?)", t.Date, t.Title, t.Comment, t.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func Tasks(limit int) ([]Task, error) {
	tasks := []Task{}
	rows, err := db.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date,id LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func GetTask(id string) (*Task, error) {
	var t Task
	err := db.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func change(query string, args ...any) error {
	res, err := db.Exec(query, args...)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func UpdateTask(t *Task) error {
	return change("UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?", t.Date, t.Title, t.Comment, t.Repeat, t.ID)
}

func DeleteTask(id string) error {
	return change("DELETE FROM scheduler WHERE id = ?", id)
}

func UpdateDate(next string, t *Task) error {
	return change("UPDATE scheduler SET date = ? WHERE id = ?", next, t.ID)
}
