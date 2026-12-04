package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	// initialize a new httprouter instance
	router := httprouter.New()

	// Default 404
	router.NotFound = http.HandlerFunc(app.notFoundResponse)

	// Default 405
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	// register endpoints and their corresponding handler functions
	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)
	router.HandlerFunc(http.MethodPost, "/v1/movies", app.createMovieHandler)
	router.HandlerFunc(http.MethodGet, "/v1/movies/:id", app.showMovieHandler)

	// return the router instance
	return router
}
