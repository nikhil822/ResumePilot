package main

import (
	"log"
	"resume-pilot/internal/api"
)

func main() {

	router := api.NewRouter()

	log.Println("Server starting on :8080")

	router.Run(":8080")
}
