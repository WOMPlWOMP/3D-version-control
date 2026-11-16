package main

import (
	"fmt"
	"log"
	"net/http"
	"server/src"
)

const port int = 8080

func main() {
	src.Handler()

	fmt.Printf("Server listens on port %v", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(": %v", port), nil))
}
