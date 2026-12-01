package main

import (
	"context"
	"errors"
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
	rooms, ok := app.roomDatabase.FindAll()
	if !ok {
		return nil
	}

	activeRooms := []data.Room{}
	for i := range rooms {
		if rooms[i].UpdatedAt.After(time.Now().Add(time.Hour * -5)) {
			activeRooms = append(activeRooms, rooms[i])
		} else {
			app.roomDatabase.Remove(rooms[i].ID.String())
		}
	}

	sort.Slice(activeRooms, func(i, j int) bool {
		return activeRooms[i].CreatedAt.After(rooms[j].CreatedAt)
	})

	return rooms
}

func (app *application) findById(id uuid.UUID) (data.Room, bool) {
	return app.roomDatabase.FindById(id.String())
}

func (app *application) createRoomHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Creating new room")
	var input data.CreateRoomRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	adminUser, ok := app.getContextUser(r)
	if !ok {
		app.unauthenticatedErrorResponse(w, r)
		return
	}

	var newRoom data.Room = data.Room{
		ID:         uuid.New(),
		Name:       input.Name,
		Password:   input.Password,
		Scale:      input.Scale,
		VotingTime: input.VotingTime,
		CreatedAt:  time.Now(),
		Status:     data.WaitingMembers,
		UpdatedAt:  time.Now(),
		Participants: []data.Participant{
			{
				User:    adminUser,
				IsAdmin: true,
			},
		},
	}

	v := validator.New()
	if data.ValidateRoom(v, &newRoom); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	app.roomDatabase.Save(newRoom.ID.String(), newRoom)
	app.hubs.GetOrCreate(newRoom.ID.String())
	lobbyHub := app.hubs.GetOrCreate(LOBBY_HUB)
	if err := lobbyHub.BroadcastTemplate(context.Background(), ui.NewRoomOOBFragment(newRoom)); err != nil {
		app.logger.Error("failed to broadcast new room", "error", err, "room_id", newRoom.ID.String())
	}

	w.Header().Set("HX-Redirect", fmt.Sprintf("/rooms/%s", newRoom.ID.String()))
	w.WriteHeader(http.StatusCreated)
}

func (app *application) roomsPageHandler(w http.ResponseWriter, r *http.Request) {
	rooms := app.listAllOpenRooms()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := ui.RoomsPage(rooms).Render(r.Context(), w); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) joinLobbyHubHanlder(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Someone has attempted a connection")
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		app.logger.Error("Failed to establish a websocket connection", "err", err)
		return
	}
	defer c.CloseNow()

	lobbyHub := app.hubs.GetOrCreate(LOBBY_HUB)

	lobbyHub.Add(c)
	defer lobbyHub.Delete(c)

	for {
		if _, _, err := c.Read(r.Context()); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusNormalClosure && websocket.CloseStatus(err) != websocket.StatusGoingAway {
				app.logger.Error("Websocket read error", "remote_addr", r.RemoteAddr, "err", err)
			}
			return
		}
	}
}

func (app *application) joinRoomHubHanlder(w http.ResponseWriter, r *http.Request) {
	id, err := app.readUuidParam(r)
	if err != nil {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())

	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	app.logger.Info("Someone has attempted a connection")
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		app.logger.Error("Failed to establish a websocket connection", "err", err)
		return
	}
	defer c.CloseNow()

	roomHub := app.hubs.GetOrCreate(room.ID.String())
	roomHub.Add(c)
	defer roomHub.Delete(c)

	for {
		if _, _, err := c.Read(r.Context()); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusNormalClosure && websocket.CloseStatus(err) != websocket.StatusGoingAway {
				app.logger.Error("Websocket read error", "remote_addr", r.RemoteAddr, "err", err)
			}
			return
		}
	}
}

func (app *application) getRoomPageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	id, err := app.readUuidParam(r)
	if err != nil {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())

	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	user, ok := app.getContextUser(r)
	if !ok {
		app.unauthenticatedErrorResponse(w, r)
		return
	}

	isUserAdmin := isUserRoomAdmin(user, room)

	switch room.Status {
	case data.WaitingMembers:
		names := make([]string, len(room.Participants))
		for i, p := range room.Participants {
			names[i] = p.User.Name
		}
		if isUserAdmin {
			if err := ui.RoomAdminPendingPage(room, names).Render(r.Context(), w); err != nil {
				app.serverErrorResponse(w, r, err)
			}
		} else {
			if err := ui.RoomMemberPendingPage(room, names).Render(r.Context(), w); err != nil {
				app.serverErrorResponse(w, r, err)
			}
		}
	case data.OnGoing:
		if err := ui.RoomOnGoingPage(room).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	case data.Finished:
		if err := ui.RoomFinishedPage(room).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	default:
		if err := ui.RoomNotFoundPage(room.ID.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	}
}

func (app *application) roomsDBDump(w http.ResponseWriter, r *http.Request) {
	rooms := app.listAllOpenRooms()
	headers := make(http.Header)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	app.writeJSON(w, http.StatusCreated, envelope{"room": rooms}, headers)
}

func (app *application) joinRoomHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readUuidParam(r)
	if err != nil {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	user, ok := app.getContextUser(r)
	if !ok {
		app.unauthenticatedErrorResponse(w, r)
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())
	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		app.notFoundResponse(w, r)
		return
	}

	if room.Status != data.WaitingMembers {
		app.badRequestResponse(w, r, errors.New("You can't join a session that is already in progress"))
		return
	}

	var input data.JoinRoomRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if input.Password == "" {
		app.badRequestResponse(w, r, errors.New("Password must be provided"))
		return
	} else if input.Password != room.Password {
		app.unauthorizedRequestResponse(w, r, "room: "+room.ID.String(), user.ID.String())
		return
	}

	for _, p := range room.Participants {
		if p.User.ID == user.ID {
			app.conflictRequestResponse(w, r, "This user already belongs to this room")
			return
		}
	}

	room.UpdatedAt = time.Now()
	room.Participants = append(room.Participants, data.Participant{
		User:    user,
		IsAdmin: false,
	})
	app.roomDatabase.Save(room.ID.String(), room)
	roomHub := app.hubs.GetOrCreate(room.ID.String())

	if err := roomHub.BroadcastTemplate(context.Background(), ui.NewPlayerOOBFragment(user.Name)); err != nil {
		app.logger.Error("failed to broadcast new room", "error", err, "room_id", room.ID.String())
	}

	w.Header().Set("HX-Redirect", fmt.Sprintf("/rooms/%s", room.ID.String()))
	w.WriteHeader(http.StatusCreated)
}

func (app *application) startEstimatingHandler(w http.ResponseWriter, r *http.Request) {

	id, err := app.readUuidParam(r)
	if err != nil {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	user, ok := app.getContextUser(r)
	if !ok {
		app.unauthenticatedErrorResponse(w, r)
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())
	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		app.notFoundResponse(w, r)
		return
	}

	if room.Status != data.WaitingMembers {
		app.badRequestResponse(w, r, errors.New("You can't start a session that is already in progress"))
		return
	}

	if isUserAdmin := isUserRoomAdmin(user, room); !isUserAdmin {
		app.forbiddenRequestResponse(w, r, "Only room admins can start the estimation process")
		return
	}

	room.UpdatedAt = time.Now()
	room.Status = data.OnGoing
	app.roomDatabase.Save(room.ID.String(), room)

	roomHub := app.hubs.GetOrCreate(room.ID.String())

	if err := roomHub.BroadcastTemplate(context.Background(), ui.EstimatingStartOOBFragment(user.Name)); err != nil {
		app.logger.Error("failed to broadcast new room", "error", err, "room_id", room.ID.String())
	}

}

func isUserRoomAdmin(user data.User, room data.Room) bool {
	for _, p := range room.Participants {
		if p.User.ID == user.ID {
			return p.IsAdmin
		}
	}
	return false
}
