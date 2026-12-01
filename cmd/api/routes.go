package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()
	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)
	router.ServeFiles("/static/*filepath", http.Dir("./ui/static"))

	router.HandlerFunc(http.MethodGet, "/", app.loginPageHandler)
	router.HandlerFunc(http.MethodGet, "/rooms", app.roomsPageHandler)
	router.HandlerFunc(http.MethodGet, "/rooms/:id", app.getRoomPageHandler)

	router.HandlerFunc(http.MethodGet, "/api/v1/health", app.healthcheckHandler)
	router.HandlerFunc(http.MethodPost, "/api/v1/sign-up", app.signUpHandler)
	router.HandlerFunc(http.MethodPost, "/api/v1/create-room", app.createRoomHandler)
	router.HandlerFunc(http.MethodGet, "/api/v1/ws/rooms", app.joinRoomHubHanlder)

	router.HandlerFunc(http.MethodGet, "/api/v1/room-dump", app.roomsDBDump)
	router.HandlerFunc(http.MethodGet, "/api/v1/users-dump", app.usersDBDump)

	return app.recoverPanic(router)
}
