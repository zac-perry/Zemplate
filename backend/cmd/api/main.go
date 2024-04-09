package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	// import my server package from internal
)

// func HelloHandler(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.Write([]byte(`{"message": "poggers"}`))
// }

// func main() {
// 	mux := mux.NewRouter()

// 	// Register the handler functions
// 	mux.HandleFunc("/hello", HelloHandler).Methods("GET")

// 	// Setup CORS middleware (for local development)
// 	// Will need to be configured properly in production
// 	handler := cors.Default().Handler(mux)

// 	// Start the server
// 	log.Println("Starting server on :8080")
// 	err := http.ListenAndServe(":8080", handler)
// 	log.Fatal(err)
// }

func run(ctx context.Context, w io.Writer, args []string) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	// listen for errors from the server goroutine
	err := make(chan error, 1)

	// start the server in a goroutine
	go func() {
		err <- NewServer(ctx, w, args)
	}()

	// wait for either a signal or an error
	select {
	case <-ctx.Done():
		return ctx.Err()
	case e := <-err:
		return e
	}

}

func main() {
	ctx := context.Background()

	if err := run(ctx, os.Stdout, os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
