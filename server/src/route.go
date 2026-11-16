package src

import (
	"net/http"
)

func Handler() {
	http.HandleFunc("/api/send", receive)
}
