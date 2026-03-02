package main

import (
	"log"
	"net/http"
	"remember/cmd/env"
	"remember/internal/ollama"
	"remember/internal/postgres"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	envFile := env.NewEnvFile()
	mux := http.NewServeMux()
	erroLogger := NewErrorLogger()
	infoLogger := NewInfoLogger()

	db := &postgres.PostgresDB{
		EnvFile:     envFile,
		InfoLogger:  infoLogger,
		ErrorLogger: erroLogger,
	}

	ollamaClient := &ollama.Ollama{
    EnvFile:     envFile,
    InfoLogger:  infoLogger,
    ErrorLogger: erroLogger,
}

	if err := db.Connect(); err != nil {
		erroLogger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	app := Config{
		Mux:         mux,
		EnvFile:     envFile,
		ErrorLogger: erroLogger,
		InfoLogger:  infoLogger,
		DB:          db,
		Ollama: ollamaClient,
	}

	app.Listen()
}
