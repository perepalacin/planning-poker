package main

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"
	"uuid"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/perepalacin/internal/data"
	"github.com/perepalacin/internal/ui"
	"golang.org/x/time/rate"
)

func (app *application) createRoomHandler(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("Someone has attempted a connection")
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		app.logger.Error("Failed to establish a websocket connection", "err", err)
		return
	}
	defer c.CloseNow()

	app.roomHub.add(c)
	defer app.roomHub.delete(c)

	l := rate.NewLimiter(rate.Every(time.Millisecond*100), 10)
	for {
		err = app.handleCreateRoom(r.Context(), c, l)
		if websocket.CloseStatus(err) == websocket.StatusNormalClosure || websocket.CloseStatus(err) == websocket.StatusGoingAway {
			return
		}
		if err != nil {
			app.logger.Error("Failed to broadcast the newly created room", "remote_addr", r.RemoteAddr, "err", err)
			return
		}
	}
}

func (app *application) handleCreateRoom(ctx context.Context, c *websocket.Conn, l *rate.Limiter) error {
	if err := l.Wait(context.Background()); err != nil {
		return err
	}

	var input data.CreateRoomRequest

	if err := wsjson.Read(ctx, c, &input); err != nil {
		return err
	}

	app.logger.Info("create-room message received")

	var newRoom data.Room

	if input.Name != "" {
		newRoom.Name = input.Name
	}
	if input.Scale != -1 {
		newRoom.Scale = input.Scale
	}
	if input.VotingTime != 2 {
		newRoom.VotingTime = input.VotingTime
	}
	newRoom.CreatedAt = time.Now()
	newRoom.ID = uuid.New()
	app.database.Save(uuid.New().String(), newRoom)

	if err := app.roomHub.broadcastTemplate(ctx, ui.MessageFragment(newRoom.Name)); err != nil {
		return fmt.Errorf("Failed to render templ fragment: %w", err)
	}
	return nil
}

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
