package main

import (
	"embed"
	"fmt"

	
	_ "github.com/lib/pq"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var db *sqlx.DB

func initDB(dsn string) error {
	conn, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return err
	}
	db = conn
	return nil
}

func migrate() error {
	data, err := migrationFiles.ReadFile("migrations/init.sql")
	if err != nil {
		return fmt.Errorf("failed to read migration: %w", err)
	}

	if _, err := db.Exec(string(data)); err != nil {
		return fmt.Errorf("failed to run migration: %w", err)
	}
	return nil
}
