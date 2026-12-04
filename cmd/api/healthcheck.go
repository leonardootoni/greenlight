package main

import (
	"net/http"
	"time"
)

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {

	data := envelope{
		"status": "available",
		"system_info": map[string]any{
			"environment": app.config.env,
			"version":     version,
			"timestamp":   time.Now().Local().Format(time.RFC3339Nano),
		},
	}

	err := app.writeJSON(w, http.StatusOK, envelope{"healthcheck": data}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}
