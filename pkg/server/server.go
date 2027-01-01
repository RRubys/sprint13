package server

import (
	"log"
	"net/http"

	"planner/pkg/api"
	"planner/pkg/db"
)

func Run(path string) error {
	if err := db.Init(path); err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Database closure: %v", err)
		}
	}()

	api.Init()
	http.Handle("/", http.FileServer(http.Dir("web")))
	return http.ListenAndServe(":7540", nil)
}
