package mappers

import (
	"errors"
	"remember/internal/postgres/models"
)

func RequestToSession(req *models.ChatRequest) (*models.Session, error) {
	systemPrompt := ""

	if len(req.Messages) > 0 && req.Messages[0].Role == "system" {
		systemPrompt = req.Messages[0].Content
	}

	return &models.Session{
		Title:        "Nueva conversación", //*TODO need to make titles.
		Models:       []string{req.Model},
		Provider:     "ollama", //*TODO check always for provider, not hardcoging it.
		SystemPrompt: systemPrompt,
	}, nil
}

func ResponseToMessage(res *models.ChatResponse, sessionID string) (*models.Message, error) {

	if len(res.Choices) == 0 {
		return nil, errors.New("no choices in response")
	}

	promptTokens := res.Usage.PromptTokens
	completionTokens := res.Usage.CompletionTokens

	return &models.Message{
		SessionID:        sessionID,
		Role:             res.Choices[0].Message.Role,
		Content:          res.Choices[0].Message.Content,
		Model:            res.Model,
		PromptTokens:     &promptTokens,
		CompletionTokens: &completionTokens,
	}, nil

}
