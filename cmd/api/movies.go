package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/leonardootoni/greenlight/internal/models"
)

func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	// Placeholder implementation for creating a movie
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Movie created successfully")
}

func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {

	// Convert the id parameter to an integer
	id, err := app.readIDParam(r)
	if err != nil || id < 1 {
		app.notFoundResponse(w, r)
		return
	}

	movie := &models.Movie{
		ID:        id,
		CreatedAt: time.Now(),
		Title:     "Inception",
		Year:      2010,
		Runtime:   models.Runtime(time.Hour + 42*time.Minute),
		Genres:    []string{"Action", "Sci-Fi"},
		Version:   1,
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"movie": movie}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
