package services

import (
	"context"
	"log"
	"net/http"
	"remember/internal/mappers"
	"remember/internal/postgres/models"
	"remember/internal/postgres/store"
)

type MessagesServices struct {
	Store      *store.Store
	InfoLogger *log.Logger
}

func NewMessageServices(store *store.Store, infoLogger *log.Logger) *MessagesServices {
	return &MessagesServices{
		Store:      store,
		InfoLogger: infoLogger,
	}
}

func (ms *MessagesServices) ServiceNewMessage(ctx context.Context, chatResponse *models.ChatResponse, contentMsg, role, model, sessionID string) *ServiceError {

	newMessage, errM := mappers.ResponseToMessage(chatResponse, sessionID)
	if errM != nil {
		return NewServiceError(http.StatusInternalServerError, "error maping response to message", errM)
	}

	err := ms.Store.Messages.CreateNewMessage(ctx, newMessage)
	if err != nil {
		return NewServiceError(http.StatusInternalServerError, "error quering to DB", err)
	}

	newMessageToDb, errU := mappers.RequestToDBMessage(contentMsg, role, model, sessionID)
	if errU != nil {
		return NewServiceError(http.StatusInternalServerError, "error maping data from user to DB", errU)
	}

	err = ms.Store.Messages.CreateNewMessage(ctx, newMessageToDb)
	if err != nil {
		return NewServiceError(http.StatusInternalServerError, "error quering to DB", err)
	}

	return nil
}
