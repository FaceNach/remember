package ollama

import (
	"bytes"
	"io"
	"log"
	"net/http"

	"remember/cmd/env"
)

type Ollama struct {
	EnvFile     *env.EnvFile
	ErrorLogger *log.Logger
	InfoLogger  *log.Logger
}

func (o *Ollama) ChatCompletions(data []byte) ([]byte, error) {

	resp, err := http.Post(o.EnvFile.OLLAMA_URL+"/v1/chat/completions", "application/json", bytes.NewReader(data))
	if err != nil {
		o.ErrorLogger.Printf("Error: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	out, err := io.ReadAll(resp.Body)
	if err != nil {
		o.ErrorLogger.Printf("Error: %v", err)
		return nil, err
	}

	o.InfoLogger.Println("successful request to Ollama")

	return out, nil
}
