package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/yadukrishnan2004/user-service/internal/config"

	_ "github.com/lib/pq"
)

func NewPostgres(cfg *config.Config) *sql.DB {

	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}