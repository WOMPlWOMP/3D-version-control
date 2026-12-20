package src

import (
	"net/http"
)

func Handler(mux *http.ServeMux) {
	loadDatabase()

	mux.HandleFunc("/api/send", receive)
	mux.HandleFunc("/api/token", generate)
	mux.HandleFunc("/api/files", files)
	mux.HandleFunc("/api/files/{id}", file)
}
