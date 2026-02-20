package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func NewPostgresConnection() *sql.DB {
	connStr := "host=localhost port=5432 user=postgres password=shreya12 dbname=food_delivery sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Database unreachable:", err)
	}

	fmt.Println("✅ Connected to PostgreSQL!")

	return db
}
