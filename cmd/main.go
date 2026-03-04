package main

import (
	"log"
	"net/http"
	"remember/cmd/env"
	"remember/internal/ollama"
	"remember/internal/postgres"
	"remember/internal/postgres/store"
	"remember/internal/services"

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
	errorLogger := NewErrorLogger()
	infoLogger := NewInfoLogger()

	db := postgres.New(envFile, errorLogger, infoLogger)
	ollamaClient := ollama.New(envFile, errorLogger, infoLogger)
	store := store.New(db, infoLogger)
	sessionsServices := services.NewSessionService(store, infoLogger)
	messagesServices := services.NewMessageServices(store, infoLogger)

	if err := db.Connect(); err != nil {
		errorLogger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	app := Config{
		Mux:              mux,
		EnvFile:          envFile,
		ErrorLogger:      errorLogger,
		InfoLogger:       infoLogger,
		DB:               db,
		Ollama:           ollamaClient,
		SessionsServices: sessionsServices,
		MessagesServices: messagesServices,
	}

	app.Listen()
}
