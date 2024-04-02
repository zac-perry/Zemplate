package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	// define routes

	log.Print("starting server on :8080")

	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}
