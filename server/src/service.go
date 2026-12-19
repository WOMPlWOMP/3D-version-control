package src

import (
	"errors"
	"net/http"
)

func saveUser(token string) bool {
	sql := `
		INSERT INTO users (token)
		VALUES(?);
	`

	rows, err := DB.Exec(sql, token)

	if err != nil {
		return false
	}

	res, err := rows.RowsAffected()
	if err != nil {
		return false
	}

	return res > 0
}

func exists(token string) bool {
	sql := `
		SELECT *
		FROM users
		WHERE token = ?;
	`

	rows, err := DB.Exec(sql, token)

	if err != nil {
		return false
	}

	res, err := rows.RowsAffected()
	if err != nil {
		return false
	}

	return res > 0
}

func saveFileIDdb(token string, fileID string) bool {
	sql := `
		INSERT INTO files (file_id, user_id)
		VALUES (?, ?);
	`
	id, err := getUserID(token)

	if err != nil {
		return false
	}

	rows, err := DB.Exec(sql, fileID, id)

	if err != nil {
		return false
	}

	res, err := rows.RowsAffected()
	if err != nil {
		return false
	}

	return res > 0
}

func getUserID(token string) (int, error) {
	var id int = -1

	sql := `
		SELECT id
		FROM users
		WHERE token = ?;
	`

	err := DB.QueryRow(sql, token).Scan(&id)

	if err != nil {
		return id, err
	}

	return id, nil
}

func getFiles(id int) ([]string, error) {
	sql := `
		SELECT file_id
		FROM files
		WHERE user_id = ?
	`

	res, err := DB.Query(sql, id)
	if err != nil {
		return nil, err
	}

	var temp []string

	for res.Next() {
		var fileName string

		err := res.Scan(&fileName)
		if err == nil && res.Err() == nil {
			temp = append(temp, fileName)
		}
	}

	if len(temp) < 1 {
		return nil, errors.New("No files exists to this user")
	}

	return temp, nil
}

func getFilesID(token string, w http.ResponseWriter) error {
	id, err := getUserID(token)
	if err != nil {
		return err
	}

	files, err := getFiles(id)

	if err != nil {
		return err
	}

	writeBytes(files, w)

	return nil
}

func getFile(token string, file_id string, w http.ResponseWriter) error {
	user_id, err := getUserID(token)
	if err != nil {
		return err
	}

	sql := `
		SELECT * 
		FROM files
		WHERE file_id = ? AND user_id = ?
	`

	rows, err := DB.Exec(sql, file_id, user_id)
	if err != nil {
		return err
	}

	res, err := rows.RowsAffected()
	if err != nil || res == 1 {
		return err
	}

	fileErr := sendFile(user_id, file_id, w)
	if fileErr != nil {
		return fileErr
	}

	return nil
}
