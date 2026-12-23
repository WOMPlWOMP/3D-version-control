package main

import (
	"fmt"
	"log"
	"net/http"
	"server/src"

	env "go-slim.dev/env"
	_ "modernc.org/sqlite"
)

func main() {
	loadEnv()
	port := env.Int("PORT", 80)

	mux := http.NewServeMux()
	src.Handler(mux)
	fmt.Printf("Server listens on port %v\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", port), mux))
}

func loadEnv() {
	err := env.Init()
	if err != nil {
		log.Fatal(err)
	}

	env.Lock()
}
