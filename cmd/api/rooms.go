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

func (app *application) createRoomHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Creating new room")
	var input data.CreateRoomRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.returnApiErrorRepsonse(w, r, http.StatusBadRequest, "Failed to parse the payload provided by the user", err)
		return
	}

	adminUser, ok := app.getContextUser(r)
	if !ok {
		app.returnApiErrorRepsonse(w, r, http.StatusUnauthorized, "principal could not be found", nil)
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
		Tickets: []data.Ticket{},
	}

	v := validator.New()
	if data.ValidateRoom(v, &newRoom); !v.Valid() {
		app.returnApiErrorRepsonse(w, r, http.StatusUnprocessableEntity, "payload is not properly formatted", &v.Errors)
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

func (app *application) listAllRoomsPageHandler(w http.ResponseWriter, r *http.Request) {
	rooms := app.listAllOpenRooms()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := ui.RoomsPage(rooms).Render(r.Context(), w); err != nil {
		app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
	}
	return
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
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())

	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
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

func (app *application) getRoomByIdPageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	id, err := app.readUuidParam(r)
	if err != nil {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())

	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	}

	user, ok := app.getContextUser(r)
	if !ok {
		app.returnApiErrorRepsonse(w, r, http.StatusUnauthorized, "principal could not be found", nil)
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
				app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
			}
		} else {
			if err := ui.RoomMemberPendingPage(room, names).Render(r.Context(), w); err != nil {
				app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
			}
		}
		return
	case data.OnGoing:
		if err := ui.RoomOnGoingPage(room).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	case data.Finished:
		if err := ui.RoomFinishedPage(room).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	default:
		if err := ui.RoomNotFoundPage(room.ID.String()).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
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
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	}

	user, ok := app.getContextUser(r)
	if !ok {
		app.returnApiErrorRepsonse(w, r, http.StatusUnauthorized, "principal could not be found", nil)
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())
	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
			return
		}
		app.returnApiErrorRepsonse(w, r, http.StatusNotFound, "the resource you are trying to access doesn't exist", nil)
		return
	}

	if room.Status != data.WaitingMembers {
		app.returnApiErrorRepsonse(w, r, http.StatusBadRequest, "you can't join a session that is already in progress", nil)
		return
	}

	var input data.JoinRoomRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.returnApiErrorRepsonse(w, r, http.StatusUnprocessableEntity, "payload could not be processed", nil)
		return
	}

	if input.Password == "" {
		app.returnApiErrorRepsonse(w, r, http.StatusBadRequest, "password must be provided", nil)
		return
	} else if input.Password != room.Password {
		app.returnApiErrorRepsonse(w, r, http.StatusUnauthorized, "wrong password, room: "+room.ID.String(), nil)
		return
	}

	for _, p := range room.Participants {
		if p.User.ID == user.ID {
			app.returnApiErrorRepsonse(w, r, http.StatusConflict, "this user already belongs to this room", nil)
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
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
		}
		return
	}

	user, ok := app.getContextUser(r)
	if !ok {
		app.returnApiErrorRepsonse(w, r, http.StatusUnauthorized, "principal could not be found", nil)
		return
	}

	room, ok := app.roomDatabase.FindById(id.String())
	if !ok {
		if err := ui.RoomNotFoundPage(id.String()).Render(r.Context(), w); err != nil {
			app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
			return
		}
		app.returnApiErrorRepsonse(w, r, http.StatusNotFound, "the resource you are trying to access could not be found", nil)
		return
	}

	if room.Status != data.WaitingMembers {
		app.returnApiErrorRepsonse(w, r, http.StatusBadRequest, "You can't start a session that is already in progress or finished", nil)
		return
	}

	isUserAdmin := isUserRoomAdmin(user, room)
	if !isUserAdmin {
		app.returnApiErrorRepsonse(w, r, http.StatusForbidden, "Only room admins can start the estimation process", nil)
		return
	}

	room.UpdatedAt = time.Now()
	room.Status = data.OnGoing
	app.roomDatabase.Save(room.ID.String(), room)

	roomHub := app.hubs.GetOrCreate(room.ID.String())

	if err := roomHub.BroadcastTemplate(context.Background(), ui.EstimatingStartOOBFragment(isUserAdmin, "http://www.google.com", 1, len(room.Participants))); err != nil {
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
