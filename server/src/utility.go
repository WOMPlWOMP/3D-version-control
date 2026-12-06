package src

import (
	"net/http"
	"uuid"
)

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Acces-control-Allow-origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
}

func generateToken() string {
	return uuid.New().String()
}
