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

func (app *application) roomsPageHandler(w http.ResponseWriter, r *http.Request) {
	rooms := app.listAllOpenRooms()

	// err := app.writeJSON(w, http.StatusOK, envelope{"data": data}, nil)
	// if err != nil {
	// 	app.serverErrorResponse(w, r, err)
	// }

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := ui.RoomsPage(rooms).Render(r.Context(), w); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
