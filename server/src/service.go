package src

func saveUser(token string) bool {
	sql := `
		INSERT INTO users (token)
		VALUES(?)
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
		WHERE token = ?
	`

	res, err := DB.Query(sql, token)

	if err != nil {
		return false
	}

	return res != nil
}

func saveFileIDdb(token string, fileID string) bool {
	sql := `
		INSERT INTO files (file_id, user_id)
		VALUES (?, ?)
	`
	succed, id := getUserID(token)

	if !succed {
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

func getUserID(token string) (succed bool, id int) {
	succed = true
	id = -1

	sql := `
		SELECT id
		FROM users
		WHERE token = ?
	`

	res, err := DB.Query(sql, token)

	if err != nil {
		succed = false
		return
	}

	res.Next()
	dbErr := res.Scan(&id)

	if dbErr != nil {
		succed = false
		return
	}

	return
}
