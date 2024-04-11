package tests

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/ZacPerry-dev/Zemplate/backend/internal/server"
	"github.com/matryer/is"
)

func TestHelloHandler(t *testing.T) {
	is := is.New(t)

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)

	go server.Run(ctx, os.Stdout)

	_, err := http.NewRequest("GET", "http://localhost:8080/hello", nil)
	is.NoErr(err)
}

func TestHealthHandler(t *testing.T) {
	is := is.New(t)

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)

	go server.Run(ctx, os.Stdout)

	_, err := http.NewRequest("GET", "http://localhost:8080/health", nil)
	is.NoErr(err)
}
