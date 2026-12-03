package main

import (
	"context"
	"net/http"
	"time"

	"github.com/perepalacin/internal/data"
	"github.com/perepalacin/internal/ui"
)

func (app *application) submitTicketForEstimation(w http.ResponseWriter, r *http.Request) {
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

	if room.Status != data.OnGoing {
		app.returnApiErrorRepsonse(w, r, http.StatusBadRequest, "You can't start a session that is already in progress or finished", nil)
		return
	}

	isUserAdmin := isUserRoomAdmin(user, room)
	if !isUserAdmin {
		app.returnApiErrorRepsonse(w, r, http.StatusForbidden, "Only room admins can start the estimation process", nil)
		return
	}

	room.UpdatedAt = time.Now()

	if len(room.Tickets) != 0 && room.Tickets[len(room.Tickets)-1].State != data.Estimated {
		app.returnApiErrorRepsonse(w, r, http.StatusConflict, "you cannot submit another ticket for estimation when another ticket is still pending estimation", nil)
		return
	}

	// app.roomDatabase.Save(room.ID.String(), room)
	roomHub := app.hubs.GetOrCreate(room.ID.String())
	if err := roomHub.BroadcastTemplate(context.Background(), ui.EstimatingStartOOBFragment(isUserAdmin, "http://www.google.com", 1, len(room.Participants))); err != nil {
		app.logger.Error("failed to broadcast new room", "error", err, "room_id", room.ID.String())
	}
}
