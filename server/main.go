package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"server/src"

	_ "github.com/glebarez/go-sqlite"
	env "go-slim.dev/env"
)

func main() {
	loadDatabase()
	loadEnv()

	port := env.Int("PORT", 80)
	src.Handler()
	fmt.Printf("Server listens on port %v", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(": %v", port), nil))
}

func loadDatabase() {
	db, err := sql.Open("sqlite", "./db/server.db")

	if err != nil {
		log.Fatal(err)
	}

	sql := `
		CREATE TABLE IF NOT EXISTS users (
			id int AUTO_INCREMENT PRIMARY KEY,
			token VARCHAR(255)
		);

		CREATE TABLE IF NOT EXISTS files (
			id int AUTO_INCREMENT PRIMARY KEY,
			file_id VARCHAR(255),
			user_id int REFERENCES users(id)
		);
	`

	db.Exec(sql)

	defer db.Close()
}

func loadEnv() {
	err := env.Init()
	if err != nil {
		log.Fatal(err)
	}

	env.Lock()
}
