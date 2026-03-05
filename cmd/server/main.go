package main

import (
	"log"
	"os"
	"resume-pilot/internal/api"

	"github.com/joho/godotenv"
)

func main() {

	//load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found!")
	}

	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		log.Fatal("ANTHROPIC_API_KEY is required but not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := api.NewRouter()

	log.Printf("Server starting on :%s", port)

	router.Run(":" + port)
}
