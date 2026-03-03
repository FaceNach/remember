package main

import (
	"log"
	"net/http"
	"remember/cmd/env"
	"remember/internal/ollama"
	"remember/internal/postgres"
	"remember/internal/postgres/store"
)

type Config struct {
	EnvFile     *env.EnvFile
	Mux         *http.ServeMux
	ErrorLogger *log.Logger
	InfoLogger  *log.Logger
	DB          *postgres.PostgresDB
	Ollama      *ollama.Ollama
	Store       *store.Store
}
