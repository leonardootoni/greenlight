package main

import (
	"fmt"
	"net/http"
)

// the logError method is a helper for loggin an error message, along
// with the current request method and URL as attributes in the log entry.
func (app *application) logError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.RequestURI
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri)
}

// helper for sending JSON-formatted error messages to the client with a given status code and message.
func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, status int, message any) {
	// create a new envelope containing the error message
	env := envelope{"error": message}

	// write the error message as a JSON response with the specified status code
	err := app.writeJSON(w, status, env, nil)
	if err != nil {
		app.logError(r, err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// helper to be used when the application encounters an unexpected error at runtime.
func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)
	message := "the server encountered a problem and could not process your request"
	app.errorResponse(w, r, http.StatusInternalServerError, message)
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "the requested resource could not be found"
	app.errorResponse(w, r, http.StatusNotFound, message)
}

func (app *application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("the %s method is not supported for this resource", r.Method)
	app.errorResponse(w, r, http.StatusMethodNotAllowed, message)
}
