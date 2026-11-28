package main

import (
	"net/http"

	"github.com/perepalacin/internal/ui"
)

func (app *application) homeHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Home page requested")
	err := ui.Hello().Render(r.Context(), w)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
