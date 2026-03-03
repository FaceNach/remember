package store

import (
	"context"
	"log"
	"remember/internal/postgres"
	"remember/internal/postgres/models"
)

type SessionsRepository struct {
	db          *postgres.PostgresDB
	ErrorLogger *log.Logger
	InfoLogger  *log.Logger
}

func (s *SessionsRepository) CreateNewSession(ctx context.Context, session *models.Session) error {

	query := `INSERT INTO sessions (title, models, provider, system_prompt) 
             VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`

	err := s.db.Conn.QueryRow(ctx, query, session.Title, session.Models, session.Provider, session.SystemPrompt).
		Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt)

	if err != nil {
		s.ErrorLogger.Printf("Error creating session: %v", err)
		return err
	}

	s.InfoLogger.Printf("Session created: %s", session.ID)
	return nil
}
