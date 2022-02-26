package main

import (
	"net/http"
)

// declare a handler which writes a plain:text response with information about the application status, operating environment and version
func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {

	env := envelop{
		"status": "available",
		"system_info": map[string]string{
			"environment": app.config.env,
			"version":     version,
		},
	}

	err := app.writeJSON(w, http.StatusOK, env, nil)

	if err != nil {
		app.logger.Println(err)
		http.Error(w, "The server encountered a problem and could not process your request", http.StatusInternalServerError)
		return
	}

	/*
		fmt.Fprintln(w, "status: available")
		fmt.Fprintf(w, "environment: %s\n", app.config.env)
		fmt.Fprintf(w, "version: %s\n", version)
	*/
}
