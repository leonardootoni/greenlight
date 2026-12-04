package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/leonardootoni/greenlight/internal/models"
)

// Define an envelope type on JSON responses.
type envelope map[string]any

// retrieve the "id" URL paramenter from the request context
func (app *application) readIDParam(r *http.Request) (int, error) {
	params := httprouter.ParamsFromContext(r.Context())
	idParam := params.ByName("id")

	id, err := strconv.Atoi(idParam)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id parameter")
	}

	return id, nil
}

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, header http.Header) error {

	opts := []json.Options{
		json.Deterministic(true),                     // ensures the JSON output order of keys will always be the same for the same input data.
		jsontext.Multiline(true),                     // Forces the JSON output to be formatted with line breaks and indentation, making it more human-readable.
		json.WithMarshalers(models.RuntimeMarshaler), // Custom marshaler for the Runtime type to ensure it is serialized correctly in JSON responses.
	}

	js, err := json.Marshal(data, opts...)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	// loop through the headers map (which behind the scenes has the type map[string][]string)
	// and add all the header keys and values to the http.ResponseWriter's header map.
	for key, values := range header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
	return nil
}
