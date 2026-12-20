package src

import (
	"io"
	"net/http"
)

func fileReceive(w http.ResponseWriter, r *http.Request) {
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

	exErr := exists(token)
	if exErr != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	saveErr := saveFile(token, data)
	if saveErr != nil {
		w.WriteHeader(http.StatusConflict)
		return
	}
}

func token(w http.ResponseWriter, r *http.Request) {
	enableCors(w)

	token := generateID()

	err := saveUser(token)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("token", token)
	w.WriteHeader(http.StatusCreated)
}

func filesNames(w http.ResponseWriter, r *http.Request) {
	enableCors(w)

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
}

func fileSend(w http.ResponseWriter, r *http.Request) {
	enableCors(w)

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
}
