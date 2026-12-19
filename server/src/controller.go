package src

import (
	"io"
	"net/http"
)

func receive(w http.ResponseWriter, r *http.Request) {
	enableCors(w)

	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusFailedDependency)
		return
	}

	token := r.Header.Get("token")
	if token == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if !exists(token) {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if !saveFile(token, data) {
		w.WriteHeader(http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func generate(w http.ResponseWriter, r *http.Request) {
	enableCors(w)

	token := generateID()

	if !saveUser(token) {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("token", token)
	w.WriteHeader(http.StatusCreated)
}

func files(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("token")
	if token == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	err := getFilesID(token, w)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func file(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("token")
	if token == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	id := r.PathValue("id")
	err := getFile(token, id, w)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}
