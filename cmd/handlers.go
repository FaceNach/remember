package main

import (
	"encoding/json"
	"io"
	"net/http"
	"remember/internal/postgres/models"
)

func (app *Config) TestingThis(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"message": "Hello from Testing!!",
		"status":  "ok",
	}

	json.NewEncoder(w).Encode(response)
	app.InfoLogger.Printf("GET /hello - 200 OK")
}

func (app *Config) ChatCompletionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx := r.Context()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error getting request", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var chatRequest models.ChatRequest

	err = json.Unmarshal(data, &chatRequest)
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error parsing data", http.StatusBadRequest)
		return
	}

	newSession, errS := app.SessionsServices.ServiceNewSession(ctx, &chatRequest)
	if errS != nil {
		app.ErrorLogger.Printf("Error: %v", errS.Err)
		http.Error(w, errS.Message, errS.Code)
		return
	}

	out, err := app.Ollama.ChatCompletions(data)
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error getting request from ollama", http.StatusInternalServerError)
		return
	}

	var chatResponse models.ChatResponse

	err = json.Unmarshal(out, &chatResponse)
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error parsing data", http.StatusInternalServerError)
		return
	}

	errM := app.MessagesServices.ServiceNewMessage(ctx, &chatResponse, newSession.ID)
	if errM != nil {
		app.ErrorLogger.Printf("Error: %v", errM.Err)
		http.Error(w, errM.Message, errM.Code)
		return
	}

	app.InfoLogger.Println("successful post to ollama API")
	w.WriteHeader(http.StatusOK)

	_, err = w.Write(out)
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error encoding data", http.StatusInternalServerError)
		return
	}

}
