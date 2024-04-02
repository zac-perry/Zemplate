package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"message": "poggers"}`))
}

func main() {
	mux := mux.NewRouter()

	// Register the handler functions
	mux.HandleFunc("/hello", HelloHandler).Methods("GET")

	// Setup CORS middleware (for local development)
	// Will need to be configured properly in production
	handler := cors.Default().Handler(mux)

	// Start the server
	log.Println("Starting server on :8080")
	err := http.ListenAndServe(":8080", handler)
	log.Fatal(err)
}
