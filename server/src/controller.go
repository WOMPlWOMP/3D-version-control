package src

import (
	"fmt"
	"net/http"
)

func receive(w http.ResponseWriter, r *http.Request) {
	enableCors(w)
	fmt.Printf("\nvalue: %v", r.Body)
}
