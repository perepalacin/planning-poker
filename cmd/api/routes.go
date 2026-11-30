package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/health", app.healthcheckHandler)
	router.HandlerFunc(http.MethodGet, "/rooms", app.roomsPageHandler)
	router.HandlerFunc(http.MethodPost, "/create-room", app.createRoomHandler)
	router.HandlerFunc(http.MethodGet, "/rooms/:id", app.getRoomPageHandler)
	router.HandlerFunc(http.MethodGet, "/ws/rooms", app.joinRoomHubHanlder)
	router.ServeFiles("/static/*filepath", http.Dir("./ui/static"))

	return app.recoverPanic(router)
}
