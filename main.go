package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {	
	// Register a basic route
	fmt.Fprintf(w, "Welcome to The Go HTTP Server!")
}

func main() {
	// Register a route with a path
	http.HandleFunc("/", handler)

	// Start the server on port 8080
	fmt.Println("Server listening on port 8080")
	http.ListenAndServe(":8080", nil)
}
