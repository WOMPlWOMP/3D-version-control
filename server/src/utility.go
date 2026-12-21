package src

import (
	"fmt"
	"net/http"
	"os"
	"uuid"
)

func enableCors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Expose-Headers", "Token")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
}

func generateID() string {
	return uuid.New().String()
}

func saveFile(token string, data []byte) error {
	_, err := os.ReadDir(fmt.Sprintf("file/%v", token))
	if err != nil {
		dirErr := os.Mkdir(fmt.Sprintf("file/%v", token), 0777)
		if dirErr != nil {
			return dirErr
		}
	}

	fileID := generateID()

	saveErr := saveFileIDdb(token, fileID)
	if saveErr != nil {
		return saveErr
	}

	writeErr := os.WriteFile(fmt.Sprintf("file/%v/%v", token, fileID), data, 0777)
	if writeErr != nil {
		return writeErr
	}

	return nil
}

func writeBytes(files []string, w http.ResponseWriter) error {
	for _, v := range files {
		_, err := w.Write([]byte(v))
		if err != nil {
			return err
		}
	}

	return nil
}

func sendFile(token string, file_id string, w http.ResponseWriter) error {
	data, err := os.ReadFile(fmt.Sprintf("file/%v/%v", token, file_id))
	if err != nil {
		return err
	}

	res, err := w.Write(data)
	if err != nil || res < 0 {
		return err
	}

	return nil
}
