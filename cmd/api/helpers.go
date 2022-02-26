package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

// define an envelop type

type envelop map[string]interface{}

func (app *application) readIDParam(r *http.Request) (int64, error) {

	params := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.ParseInt(params.ByName("id"), 10, 64)

	if err != nil || id < 1 {
		return 0, errors.New("invalid id parameter")
	}

	return id, nil

}

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelop, headers http.Header) error {

	// encode the data to JSON, returning the error if there was one
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}

	// append a newline to the JSON. this is just a small nicely to make it easier to view in the terminal applications
	js = append(js, '\n')

	// we loop through the header map and add each header to the http.ResponseWriter header map

	for key, value := range headers {
		w.Header()[key] = value
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Write the JSON as the HTTP response body
	w.Write(js)
	// w.Write([]byte(js))

	return nil
}
