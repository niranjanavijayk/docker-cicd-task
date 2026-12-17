package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"practice/internal/handler"
	"practice/internal/repository"
	"practice/internal/service"
)

func main() {
	// The connection string comes from the environment, never from code
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(10) // reuse a limited pool of connections
	repo := repository.Postgres{DB: db}
	if err := repo.Init(context.Background()); err != nil {
		log.Fatal(err)
	}
	log.Fatal(handler.Router(service.Calculator{Store: repo}).Run(":5000"))
}
