package main

import (
	"encoding/json"
	"net/http"
)

// declare a handler which writes a plain:text response with information about the application status, operating environment and version
func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {

	data := map[string]string{
		"status":      "available",
		"environment": app.config.env,
		"version":     version,
	}

	// pass the map tp the Marshal() function. this returns a []byte slice
	js, err := json.Marshal(data)

	if err != nil {
		app.logger.Println(err)
		http.Error(w, "The server encountered a problem and could not process your request", http.StatusInternalServerError)
		return
	}

	// append a newline to the JSON. this is just a small nicely to make it easier to view in the terminal applications
	js = append(js, '\n')

	w.Header().Set("Content-Type", "application/json")
	// Write the JSON as the HTTP response body
	w.Write([]byte(js))

	/*
		fmt.Fprintln(w, "status: available")
		fmt.Fprintf(w, "environment: %s\n", app.config.env)
		fmt.Fprintf(w, "version: %s\n", version)
	*/
}
