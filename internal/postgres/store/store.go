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

func New(db *postgres.PostgresDB, infoLogger *log.Logger) *Store {
	return &Store{
		db: db,
		Sessions: &SessionsRepository{
			db:          db,
			InfoLogger:  infoLogger,
		},
		Messages: &MessagesRepository{
			db:          db,
			InfoLogger:  infoLogger,
		},
	}
}
