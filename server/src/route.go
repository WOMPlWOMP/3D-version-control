package src

import (
	"net/http"
)

func Handler() {
	loadDatabase()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/send", receive)
	mux.HandleFunc("/api/token", generate)
	mux.HandleFunc("/api/files", files)
	mux.HandleFunc("/api/files/{id}", file)
}
