package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"

	"github.com/ZacPerry-dev/Zemplate/backend/internal/server"
)

func run(ctx context.Context, w io.Writer) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()
	// Start the server and listen for incoming requests / errors
	server := server.NewServer()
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

func main() {
	ctx := context.Background()

	if err := run(ctx, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error (ctrlc): %v\n", err)
		os.Exit(1)
	}
}
