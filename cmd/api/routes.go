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

	router.Handler(http.MethodGet, "/", app.requiresUnauthenticatedUser(http.HandlerFunc(app.loginPageHandler)))
	router.Handler(http.MethodGet, "/rooms", app.requireAuthenticatedUser(http.HandlerFunc(app.listAllRoomsPageHandler)))
	router.Handler(http.MethodGet, "/rooms/:id", app.requireAuthenticatedUser(http.HandlerFunc(app.getRoomByIdPageHandler)))

	router.HandlerFunc(http.MethodGet, "/api/v1/health", app.healthcheckHandler)
	router.Handler(http.MethodPost, "/api/v1/sign-up", app.requiresUnauthenticatedUser(http.HandlerFunc(app.signUpUserHandler)))
	router.Handler(http.MethodPost, "/api/v1/create-room", app.requireAuthenticatedUser(http.HandlerFunc(app.createRoomHandler)))
	router.Handler(http.MethodPost, "/api/v1/join-room/:id", app.requireAuthenticatedUser(http.HandlerFunc(app.joinRoomHandler)))
	router.Handler(http.MethodGet, "/api/v1/ws/rooms", app.requireAuthenticatedUser(http.HandlerFunc(app.joinLobbyHubHanlder)))
	router.Handler(http.MethodGet, "/api/v1/ws/rooms/:id", app.requireAuthenticatedUser(http.HandlerFunc(app.joinRoomHubHanlder)))
	router.Handler(http.MethodPost, "/api/v1/start/:id", app.requireAuthenticatedUser(http.HandlerFunc(app.startEstimatingHandler)))

	router.Handler(http.MethodPost, "/api/v1/submit-ticket/:roomId", app.requireAuthenticatedUser(http.HandlerFunc(app.submitTicketForEstimation)))

	router.HandlerFunc(http.MethodGet, "/api/v1/rooms-dump", app.roomsDBDump)
	router.HandlerFunc(http.MethodGet, "/api/v1/users-dump", app.usersDBDump)

	return app.recoverPanic(router)
}
