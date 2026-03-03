package store

import (
	"log"
	"remember/internal/postgres"
)

type MessagesRepository struct {
	db *postgres.PostgresDB
	ErrorLogger *log.Logger
	InfoLogger *log.Logger
}