package models

import "time"

type Session struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Models       []string  `json:"models"`
	Provider     string    `json:"provider"`
	SystemPrompt string    `json:"system_prompt"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Message struct {
	ID               string    `db:"id"`
	SessionID        string    `db:"session_id"`
	Role             string    `db:"role"` // 'user' | 'assistant' | 'system'
	Content          string    `db:"content"`
	Model            string    `db:"model"`
	PromptTokens     *int      `db:"prompt_tokens"`
	CompletionTokens *int      `db:"completion_tokens"`
	DurationMs       *int      `db:"duration_ms"`
	Embedding        []float32 `db:"embedding"` // Para Fase 3
	CreatedAt        time.Time `db:"created_at"`
}
