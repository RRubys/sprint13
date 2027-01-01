package main

import (
	"log"

	"planner/pkg/server"
)

func main() {
	if err := server.Run("scheduler.db"); err != nil {
		log.Fatal(err)
	}
}
