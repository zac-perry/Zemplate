package routes

import (
	"net/http"

	"github.com/ZacPerry-dev/Zemplate/backend/internal/handlers"
)

func AddRoutes(
	mux *http.ServeMux,
	// add dependencies here
) {
	// add routes here
	mux.Handle("/hello", handlers.HandleHelloHandler("poggers"))
	mux.Handle("/health", handlers.HandleHealthHandler())
}
