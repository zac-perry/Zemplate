package server

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func NewServer(
// add dependencies here
) http.Handler {

	mux := mux.NewRouter()
	// add routes here

	var handler http.Handler = mux

	// Setup CORS middleware (for local development)
	// Will need to be configured properly in production
	handler = cors.Default().Handler(handler)

	return handler
}
