package db

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(dsn string) *sql.DB {
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        log.Fatalf("could not open db: %v", err)
    }
    if err := db.Ping(); err != nil {
        log.Fatalf("could not reach db: %v", err)
    }
    log.Println("database connected")
    return db
}
