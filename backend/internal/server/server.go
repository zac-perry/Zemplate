package server

import (
	"net/http"

	"github.com/rs/cors"

	// import routes
	"github.com/ZacPerry-dev/Zemplate/backend/internal/routes"
)

func NewServer(
// add dependencies here
) http.Handler {

	mux := http.NewServeMux()

	// add routes here
	routes.AddRoutes(mux)

	var handler http.Handler = mux

	// Setup CORS middleware (for local development)
	// Will need to be configured properly in production
	handler = cors.Default().Handler(handler)

	return handler
}
