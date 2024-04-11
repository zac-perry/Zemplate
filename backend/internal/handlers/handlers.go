package handlers

import (
	"net/http"
)

func HandleHelloHandler(poggers string) http.Handler {
	poggers2 := poggers + "2"
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"message": "` + poggers2 + `"}`))
		},
	)
}

func HandleHealthHandler() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status": "ok"}`))
		},
	)
}
