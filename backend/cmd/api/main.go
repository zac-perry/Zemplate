package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ZacPerry-dev/Zemplate/backend/internal/server"
)

func main() {
	ctx := context.Background()

	if err := server.Run(ctx, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error (ctrlc): %v\n", err)
		os.Exit(1)
	}
}
