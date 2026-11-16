package src

import (
	"fmt"
	"io"
	"net/http"
)

func receive(w http.ResponseWriter, r *http.Request) {
	enableCors(w)

	data, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Printf("{:?}", err)
	}

	fmt.Printf("{:?}", data)
}
