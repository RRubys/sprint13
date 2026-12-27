package main

import (
	"log"

	"planner/pkg/db"
	"planner/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}
	err := server.Run()
	db.Close()
	if err != nil {
		log.Fatal(err)
	}
}
