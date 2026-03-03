package mappers

import "remember/internal/postgres/models"

func MapRequestToSession(req *models.ChatRequest) *models.Session{
	systemPrompt := ""

	if len(req.Messages) > 0 && req.Messages[0].Role == "system" {
		systemPrompt = req.Messages[0].Content
	}

	return &models.Session{
		Title:        "Nueva conversación", // Más adelante podés generar un título real
		Models:       []string{req.Model},
		Provider:     "ollama",
		SystemPrompt: systemPrompt,
	}
}