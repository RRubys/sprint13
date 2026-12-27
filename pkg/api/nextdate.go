package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, start, repeat string) (string, error) {
	date, err := time.Parse(dateFormat, start)
	if err != nil {
		return "", err
	}
	var years, days int
	switch {
	case repeat == "y":
		years = 1
	case strings.HasPrefix(repeat, "d "):
		n, err := strconv.Atoi(strings.TrimPrefix(repeat, "d "))
		if err != nil || n < 1 || n > 400 {
			return "", errors.New("Wrong interval")
		}
		days = n
	default:
		return "", errors.New("Wrong rule")
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	for {
		date = date.AddDate(years, 0, days)
		if date.After(today) {
			return date.Format(dateFormat), nil
		}
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	if s := r.FormValue("now"); s != "" {
		var err error
		now, err = time.Parse(dateFormat, s)
		if err != nil {
			http.Error(w, "Wrong date", http.StatusBadRequest)
			return
		}
	}
	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Write([]byte(next))
}
