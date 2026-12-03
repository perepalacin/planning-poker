package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
)

type LogLevel int

const (
	INFO LogLevel = iota
	DEBUG
	WARN
	ERROR
)

type apiErrorResponse struct {
	Status  int
	Message string
	Err     error
}

func (app *application) logError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
		trace  = string(debug.Stack())
	)
	app.logger.Error(err.Error(), "method", method, "uri", uri, "trace", trace)
}

func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, apiError apiErrorResponse) {
	responseData := envelope{
		"status":  apiError.Status,
		"message": apiError.Message,
	}
	err := app.writeJSON(w, apiError.Status, responseData, nil)
	if err != nil {
		app.logError(r, err)
		w.WriteHeader(500)
	}
}

func (e *apiErrorResponse) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *apiErrorResponse) Unwrap() error { return e.Err }

// message refers to the message that the user will see, err is just for internal logging
func (app *application) returnApiErrorRepsonse(w http.ResponseWriter, r *http.Request, status int, message string, err error) {
	errMsg := "<nil>"
	if err != nil {
		errMsg = err.Error()
	}
	switch {
	case status >= http.StatusInternalServerError:
		app.logger.Error(fmt.Sprintf("Message: ", message, " errors: ", errMsg))
		if err != nil {
			app.logError((r), err)
		}
	default:
		app.logger.Info(fmt.Sprintf("Message: ", message, " errors: ", errMsg))
	}
	apiError := apiErrorResponse{
		Status:  status,
		Message: message,
		Err:     err,
	}

	app.errorResponse(w, r, apiError)
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "The requested resource couldn't be found"
	app.returnApiErrorRepsonse(w, r, http.StatusNotFound, message, nil)
}

func (app *application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("The %s method is not supported for this resource", r.Method)
	app.returnApiErrorRepsonse(w, r, http.StatusMethodNotAllowed, message, nil)
}
