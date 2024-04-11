package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"

	"github.com/rs/cors"

	// import routes
	"github.com/ZacPerry-dev/Zemplate/backend/internal/routes"
)

func Run(ctx context.Context, w io.Writer) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()
	// Start the server and listen for incoming requests / errors
	server := NewServer()
	errs := make(chan error, 1)

	// listen and server in a goroutine
	go func() {
		fmt.Print("Starting server on :8080\n")
		errs <- http.ListenAndServe(":8080", server)
	}()

	// block until either an error or a signal is received
	select {
	case err := <-errs:
		fmt.Fprintf(w, "error Case: %v\n", err)
		return err
	case <-ctx.Done():
		return nil
	}
}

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
