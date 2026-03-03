package main

import (
	"encoding/json"
	"io"
	"net/http"
	"remember/cmd/mappers"
	"remember/internal/postgres/models"
)

func (app *Config) TestingThis(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"message": "Hello from Testing!!",
		"status":  "ok",
	}

	json.NewEncoder(w).Encode(response)
	app.InfoLogger.Printf("GET /hello - 200 OK")
}

func (app *Config) ChatCompletionsHandler(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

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
	  http.Error(w, "error parsing data", http.StatusInternalServerError)
	  return
	}

	newSession := mappers.MapRequestToSession(&chatRequest)

	app.Store.Sessions.CreateNewSession(ctx, newSession)
	
	out, err := app.Ollama.ChatCompletions(data)
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error getting request from ollama", http.StatusInternalServerError)
		return
	}

	app.InfoLogger.Println("successfull post to ollama API")


	_, err = w.Write(out)
	if err != nil {
	  	app.ErrorLogger.Printf("Error: %v", err)
		http.Error(w, "error encoding data", http.StatusInternalServerError)
		return
	}
	
}
