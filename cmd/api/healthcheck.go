package main

import (
	"net/http"
)

func (app *application) healthCheckHanlder(w http.ResponseWriter, r *http.Request) {

	data := Envelope{
		"status": "available",
		"system_info": map[string]string{
			"environment": app.config.env,
			"version":     version,
		},
	}

	err := writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
