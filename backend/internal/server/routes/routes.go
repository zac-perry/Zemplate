package routes

import (
	"github.com/gorilla/mux"
)

func DefineRoutes() *mux.Router {
	router := mux.NewRouter()

	// Define your routes here
	router.HandleFunc("/myroute", HelloHandler).Methods("GET")

	return router
}
