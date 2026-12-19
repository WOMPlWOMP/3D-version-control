package src

import (
	"net/http"
)

func Handler() {
	loadDatabase()

	http.HandleFunc("/api/send", receive)
	http.HandleFunc("/api/token", generate)
	http.HandleFunc("/api/files", files)
}
