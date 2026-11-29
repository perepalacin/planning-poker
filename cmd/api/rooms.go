package main

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"
	"uuid"

	"github.com/coder/websocket"
	"github.com/perepalacin/internal/data"
	"github.com/perepalacin/internal/ui"
	"github.com/perepalacin/internal/validator"
)

func (app *application) listAllOpenRooms() []data.Room {
	rooms, ok := app.database.FindAll()
	if !ok {
		return nil
	}

	sort.Slice(rooms, func(i, j int) bool {
		return rooms[i].CreatedAt.After(rooms[j].CreatedAt)
	})

	return rooms
}

func (app *application) createRoomHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Creating new room")
	var input data.CreateRoomRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var newRoom data.Room = data.Room{
		ID:         uuid.New(),
		Name:       input.Name,
		Password:   input.Password,
		Scale:      input.Scale,
		VotingTime: input.VotingTime,
		CreatedAt:  time.Now(),
	}

	v := validator.New()
	if data.ValidateRoom(v, &newRoom); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	app.database.Save(newRoom.ID.String(), newRoom)

	if err := app.roomHub.broadcastTemplate(context.Background(), ui.NewRoomOOBFragment(newRoom)); err != nil {
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/rooms/%d", newRoom.ID))

	err := app.writeJSON(w, http.StatusCreated, envelope{"room": newRoom}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) roomsPageHandler(w http.ResponseWriter, r *http.Request) {
	rooms := app.listAllOpenRooms()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := ui.RoomsPage(rooms).Render(r.Context(), w); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) joinRoomHubHanlder(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Someone has attempted a connection")
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		app.logger.Error("Failed to establish a websocket connection", "err", err)
		return
	}
	defer c.CloseNow()

	app.roomHub.add(c)
	defer app.roomHub.delete(c)

	for {
		if _, _, err := c.Read(r.Context()); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusNormalClosure && websocket.CloseStatus(err) != websocket.StatusGoingAway {
				app.logger.Error("Websocket read error", "remote_addr", r.RemoteAddr, "err", err)
			}
			return
		}
	}
}
