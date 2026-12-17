package src

import (
	"fmt"
	"net/http"
	"os"
	"uuid"
)

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
	w.Header().Set("Access-Control-Expose-Headers", "token")
}

func generateID() string {
	return uuid.New().String()
}

func saveFile(token string, data []byte) bool {
	dirErr := os.Mkdir(token, 0777)
	if dirErr != nil {
		return false
	}

	fileID := generateID()

	writeErr := os.WriteFile(fmt.Sprintf("%v/%v", token, fileID), data, 0777)
	if writeErr != nil {
		return false
	}

	if !saveFileIDdb(token, fileID) {
		return false
	}

	return true
}
