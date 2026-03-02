package env

import "os"

type EnvFile struct{
	Port string
	API_HOST string
	DB_URL string
	OLLAMA_URL string
	OLLAMA_MODEL string
	OLLAMA_EMBED_MODEL string
}

func NewEnvFile() *EnvFile {
	return &EnvFile{
		Port: os.Getenv("PORT"),
		API_HOST: "APIHOST",
		DB_URL: os.Getenv("DB_URL"),
		OLLAMA_URL: os.Getenv("OLLAMA_URL"),
		OLLAMA_MODEL: os.Getenv("OLLAMA_MODEL"),
		OLLAMA_EMBED_MODEL: os.Getenv("OLLAMA_EMBED_MODEL"),
	}
}

