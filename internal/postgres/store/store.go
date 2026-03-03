package store

import (
	"log"
	"remember/internal/postgres"
)

type Store struct {
	db       *postgres.PostgresDB
	Sessions *SessionsRepository
	Messages *MessagesRepository
}

func New(db *postgres.PostgresDB, errorLogger *log.Logger, infoLogger *log.Logger) *Store {
	return &Store{
		db: db,
		Sessions: &SessionsRepository{
			db:          db,
			ErrorLogger: errorLogger,
			InfoLogger:  infoLogger,
		},
		Messages: &MessagesRepository{
			db:          db,
			ErrorLogger: errorLogger,
			InfoLogger:  infoLogger,
		},
	}
}
