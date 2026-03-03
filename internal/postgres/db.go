package postgres

import (
	"context"
	"log"
	"remember/cmd/env"

	"github.com/jackc/pgx/v5"
)

type PostgresDB struct {
	Conn        *pgx.Conn
	EnvFile     *env.EnvFile
	ErrorLogger *log.Logger
	InfoLogger  *log.Logger
}

func New(envFile *env.EnvFile, errorLogger *log.Logger, infoLogger *log.Logger) *PostgresDB {
	return &PostgresDB{
		EnvFile:     envFile,
		ErrorLogger: errorLogger,
		InfoLogger:  infoLogger,
	}
}

func (p *PostgresDB) ConnectionString() string {
	return p.EnvFile.DB_URL
}

func (p *PostgresDB) Connect() error {

	url := p.ConnectionString()

	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		p.ErrorLogger.Printf("Error: %v", err)
		return err
	}

	err = conn.Ping(context.Background())
	if err != nil {
		p.ErrorLogger.Printf("Error pinging DB: %v", err)
		return err
	}

	p.Conn = conn
	p.InfoLogger.Println("Connected to Postgres")
	return nil

}

func (p *PostgresDB) Close() error {
	if p.Conn != nil {
		return p.Conn.Close(context.Background())
	}
	return nil
}
