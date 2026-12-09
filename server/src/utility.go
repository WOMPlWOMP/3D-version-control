package src

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"uuid"
)

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Acces-control-Allow-origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
}

func generateToken() string {
	return uuid.New().String()
}

func saveUser(token string) {
	db, err := sql.Open("sqlite", "../db/server.db")

	if err != nil {
		return
	}

	sql := `
		INSERT INTO users (token)
		VALUES(?)
	`

	db.Exec(sql, token)
}

func exists(token string) bool {
	db, err := sql.Open("sqlite", "../db/server.db")

	if err != nil {
		return false
	}

	sql := `
		SELECT * 
		FROM users
		WHERE token = ?
	`

	rows, err := db.Exec(sql, token)

	if err != nil {
		return false
	}

	res, err := rows.RowsAffected()
	if err != nil {
		return false
	}

	return res > 0
}

func saveFile(token string, data []byte) bool {
	dirErr := os.Mkdir(token, 0777)
	if dirErr != nil {
		return false
	}

	fileID := generateToken()

	writeErr := os.WriteFile(fmt.Sprintf("%v/%v", token, fileID), data, 0777)
	if writeErr != nil {
		return false
	}

	if !saveFileIDdb(token, fileID) {
		return false
	}

	return true
}

func saveFileIDdb(token string, fileID string) bool {
	db, err := sql.Open("sqlite", "../db/server.db")

	if err != nil {
		return false
	}

	sql := `
		INSERT INTO files
		VALUES (?, ?)
	`

	rows, err := db.Exec(sql, fileID, token)

	if err != nil {
		return false
	}

	res, err := rows.RowsAffected()
	if err != nil {
		return false
	}

	return res > 0
}
