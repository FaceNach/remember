package store

import (
	"context"
	"log"
	"remember/internal/postgres"
	"remember/internal/postgres/models"
)

type MessagesRepository struct {
	db         *postgres.PostgresDB
	InfoLogger *log.Logger
}

func (m *MessagesRepository) CreateNewMessage(ctx context.Context, message *models.Message) error {

	query := `INSERT INTO messages (session_id, role, content, model, prompt_tokens, completion_tokens, duration_ms)
              VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`

	err := m.db.Conn.QueryRow(ctx, query,
		message.SessionID,
		message.Role,
		message.Content,
		message.Model,
		message.PromptTokens,     // *int, can be nil
		message.CompletionTokens, // *int, can be nil
		message.DurationMs,       // *int, can be nil
	).Scan(&message.ID, &message.CreatedAt)

	if err != nil {
		return err
	}

	m.InfoLogger.Printf("Message created: %s", message.ID)
	return nil
}
