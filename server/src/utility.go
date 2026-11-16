package src

import "net/http"

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Acces-control-Allow-origin", "http://localhost:1420/")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
}
