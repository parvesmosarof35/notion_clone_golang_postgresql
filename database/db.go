package database

import (
	"database/sql"
	"log"

	"notion-app/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	dbURL := config.GetEnv("DB_URL", "")
	if dbURL == "" {
		log.Fatal("DB_URL is not set in env")
	}

	var err error
	DB, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to db:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("❌ DB connection failed:", err)
	}

	log.Println("✅ DB Connected Successfully!")
	
	ensureTables()
}

func ensureTables() {
	userQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		is_verified BOOLEAN DEFAULT FALSE,
		verification_token VARCHAR(255),
		reset_token VARCHAR(255),
		reset_token_expiry TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := DB.Exec(userQuery)
	if err != nil {
		log.Fatal("Failed to create users table:", err)
	}

	noteQuery := `
	CREATE TABLE IF NOT EXISTS notes (
		id SERIAL PRIMARY KEY,
		user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
		title VARCHAR(255) NOT NULL,
		content TEXT,
		cover_image VARCHAR(512),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err = DB.Exec(noteQuery)
	if err != nil {
		log.Fatal("Failed to create notes table:", err)
	}

	// Schema drift safety
	DB.Exec(`ALTER TABLE notes ADD COLUMN IF NOT EXISTS user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;`)
	DB.Exec(`ALTER TABLE notes ADD COLUMN IF NOT EXISTS cover_image VARCHAR(512);`)
	DB.Exec(`ALTER TABLE notes ADD COLUMN IF NOT EXISTS parent_id INTEGER REFERENCES notes(id) ON DELETE CASCADE;`)

	log.Println("✅ Database tables ensured.")
}
