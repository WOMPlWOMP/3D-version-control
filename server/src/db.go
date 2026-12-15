package src

import (
	"database/sql"
	"log"
)

var DB *sql.DB

func loadDatabase() {
	var err error
	DB, err = sql.Open("sqlite", "./db/server.db")

	if err != nil {
		log.Fatal(err)
	}

	sql := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER AUTO_INCREMENT PRIMARY KEY,
			token VARCHAR(255)
		);

		CREATE TABLE IF NOT EXISTS files (
			id INTEGER AUTO_INCREMENT PRIMARY KEY,
			file_id VARCHAR(255),
			user_id INTEGER REFERENCES users(id)
		);
	`

	DB.Exec(sql)
}
