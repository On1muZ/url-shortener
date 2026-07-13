package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

func InitDB(dbURL string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	db.SetMaxOpenConns(500)
	db.SetMaxIdleConns(500)
	return db, nil
}
