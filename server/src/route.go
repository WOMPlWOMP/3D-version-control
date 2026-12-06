package src

import (
	"net/http"
)

func Handler() {
	http.HandleFunc("/api/send", receive)
	http.HandleFunc("/api/token", generate)
}
