package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
)

func (app *application) logError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
		trace  = string(debug.Stack())
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri, "trace", trace)
}

func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, status int, message any) {
	env := envelope{"error": message}

	err := app.writeJSON(w, status, env, nil)
	if err != nil {
		app.logError(r, err)
		w.WriteHeader(500)
	}
}

func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)
	message := "The server encountered a problem and could not process your request"
	app.errorResponse(w, r, http.StatusInternalServerError, message)
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "The requested resource couldn't be found"
	app.errorResponse(w, r, http.StatusNotFound, message)
}

func (app *application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("The %s method is not supported for this resource", r.Method)
	app.errorResponse(w, r, http.StatusMethodNotAllowed, message)
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.errorResponse(w, r, http.StatusBadRequest, err.Error())
}

func (app *application) failedValidationResponse(w http.ResponseWriter, r *http.Request, errors map[string]string) {
	app.errorResponse(w, r, http.StatusBadRequest, errors)
}

func (app *application) unauthenticatedErrorResponse(w http.ResponseWriter, r *http.Request) {
	message := "the user is not authenticated and thus can't issue this request"
	app.errorResponse(w, r, http.StatusUnauthorized, message)
}

func (app *application) conflictRequestResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.logger.Warn(message)
	app.errorResponse(w, r, http.StatusBadRequest, message)
}

func (app *application) unauthorizedRequestResponse(w http.ResponseWriter, r *http.Request, resource string, userId string) {
	message := fmt.Sprintf("User trying to reach unauthenitcated resource: %s, user ID: %s", resource, userId)
	app.logger.Warn(message)
	app.errorResponse(w, r, http.StatusUnauthorized, message)
}

func (app *application) forbiddenRequestResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.logger.Warn(message)
	app.errorResponse(w, r, http.StatusForbidden, message)
}
