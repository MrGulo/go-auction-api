package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	connURL := os.Getenv("DB_URL")
	if connURL == "" {
		connURL = "postgres://admin:qwerty@localhost:5432/auction_db?sslmode=disable"
	}

	var err error

	DB, err = connectWithRetry(connURL)
	if err != nil {
		log.Fatal("The database never came back online: ", err)
	}

	fmt.Println("Docker container is running and successfully connected!")

	runMigrations()
}

func connectWithRetry(connURL string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", connURL)
		if err == nil {
			err = db.Ping()
			if err == nil {
				return db, nil
			}
		}
		log.Printf("The database isn't ready yet (attempt %d/5). Waiting 3 seconds...\\n", i+1)
		time.Sleep(3 * time.Second)
	}

	return nil, err
}

func runMigrations() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS lots (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			start_price INTEGER NOT NULL,
			end_time TIMESTAMP NOT NULL,
			status TEXT NOT NULL DEFAULT 'active'
		)`,
		`CREATE TABLE IF NOT EXISTS bids (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			lot_id INTEGER NOT NULL REFERENCES lots(id) ON DELETE CASCADE,
			amount INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, query := range queries {
		_, err := DB.Exec(query)
		if err != nil {
			log.Fatal("Error creating tables (migration): ", err)
		}
	}
	fmt.Println("All database tables have been successfully checked/created.")
}
