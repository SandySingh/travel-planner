package main

import (
	"fmt"
	"net/http"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)

	jsonResponse := `{"status": "available", "environment": "development", "version": "1.0.0"}`

	fmt.Fprint(w, jsonResponse)
}
