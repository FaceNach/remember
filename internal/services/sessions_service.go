package services

import (
	"context"
	"log"
	"net/http"
	"remember/internal/mappers"
	"remember/internal/postgres/models"
	"remember/internal/postgres/store"
)

type SessionsService struct {
	Store      *store.Store
	InfoLogger *log.Logger
}

func NewSessionService(store *store.Store, infoLogger *log.Logger) *SessionsService {
	return &SessionsService{
		Store:      store,
		InfoLogger: infoLogger,
	}
}

func (ss *SessionsService) ServiceNewSession(ctx context.Context, chatRequest *models.ChatRequest) (*models.Session, *ServiceError) {

	//*TODO we need to get better dataValidation

	newSession, err := mappers.RequestToSession(chatRequest)
	if err != nil {
		return nil, NewServiceError(http.StatusInternalServerError, "error mapping request to session", err)
	}

	err = ss.Store.Sessions.CreateNewSession(ctx, newSession)
	if err != nil {
		return nil, NewServiceError(http.StatusInternalServerError, "error querying DB", err)
	}

	return newSession, nil
}
