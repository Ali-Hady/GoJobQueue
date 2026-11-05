package main

import (
	"log"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v\n, using os env vars instead", err)
	}

	db := queue.NewPostgresDB()
	defer db.Pool.Close()
}
