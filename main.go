package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

// Independent handler function
func printHello(rw http.ResponseWriter, r *http.Request) {
	log.Println("Hello, World!")
	d, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(rw, "Error reading request body", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(rw, "Hello %s\n", string(d))
}

func main() {
	// Pass the function name (not called) as the handler
	http.HandleFunc("/", printHello)
	http.ListenAndServe(":3000", nil)
}
