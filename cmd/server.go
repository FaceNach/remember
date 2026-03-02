package main

import (
	"fmt"
	"net/http"
)

func (app *Config) Listen() {
	if app.EnvFile.Port == "" {
		app.EnvFile.Port = "8200"
	}

	server := http.Server{
		Addr:    ":" + app.EnvFile.Port,
		Handler: app.Router(),
	}

	fmt.Println("Starting server on port:" + app.EnvFile.Port)
	fmt.Println("Server started!")

	err := server.ListenAndServe()
	if err != nil {
		app.ErrorLogger.Printf("Error: %v", err)
		return
	}
}
