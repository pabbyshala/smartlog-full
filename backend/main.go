package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	var dsn string
	var addr string
	flag.StringVar(&dsn, "dsn", "postgres://postgres:postgres@db:5432/smartlog?sslmode=disable", "Postgres DSN")
	flag.StringVar(&addr, "addr", ":8080", "HTTP bind address")
	flag.Parse()

	if err := initDB(dsn); err != nil {
		log.Fatalf("db connect failed: %v", err)
	}

	// run migration
	migrPath := os.Getenv("MIGRATE_SQL_PATH")
	if migrPath == "" {
		migrPath = "migrate.sql"
	}
	// assume migrate.sql present
	if err := migrate(); err != nil {
		log.Printf("migration warning: %v", err)
	}

	http.HandleFunc("/api/register", handleRegister)
	http.HandleFunc("/api/login", handleLogin)
	http.HandleFunc("/api/analyze", handleAnalyze)
	http.HandleFunc("/api/analyses", handleListAnalyses)

	fmt.Printf("Starting backend on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}