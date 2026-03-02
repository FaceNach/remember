package main

import (
	"net/http"
)



func (app *Config) Router() http.Handler {

	app.Mux.HandleFunc("GET /hello", app.TestingThis)
	app.Mux.HandleFunc("POST /v1/chat/completions", app.ChatCompletionsHandler)

	return app.Mux
}


