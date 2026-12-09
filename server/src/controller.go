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
	if token != "" {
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

	token := generateToken()

	if !saveUser(token) {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Add("token", token)
	w.WriteHeader(http.StatusOK)
}
