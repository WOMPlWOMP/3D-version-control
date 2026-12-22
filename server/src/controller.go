package src

import (
	"io"
	"net/http"
)

func fileReceive(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusFailedDependency)
		return
	}

	token := r.Header.Get("Token")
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
	token := generateID()

	err := saveUser(token)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Token", token)
	w.WriteHeader(http.StatusCreated)
}

func filesNames(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Token")
	err := getFilesID(token, w)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
}

func fileSend(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Token")
	id := r.PathValue("id")
	err := getFile(token, id, w)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
}
