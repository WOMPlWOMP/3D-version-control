package src

import (
	"net/http"
)

func Handler(mux *http.ServeMux) {
	loadDatabase()

	mux.Handle("/api/token", enableCors(http.HandlerFunc(token)))
	mux.Handle("/api/file", enableCors(checkHeader(http.HandlerFunc(fileReceive))))
	mux.Handle("/api/files", enableCors(checkHeader(http.HandlerFunc(filesNames))))
	mux.Handle("/api/files/{id}", enableCors(checkHeader(http.HandlerFunc(fileSend))))
}
