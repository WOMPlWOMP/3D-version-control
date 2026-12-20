package src

import (
	"net/http"
)

func Handler(mux *http.ServeMux) {
	loadDatabase()

	mux.HandleFunc("/api/token", token)
	mux.HandleFunc("/api/file", fileReceive)
	mux.HandleFunc("/api/files", filesNames)
	mux.HandleFunc("/api/files/{id}", fileSend)
}
