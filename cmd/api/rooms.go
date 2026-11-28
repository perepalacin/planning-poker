package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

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
		err = app.echoCreatedRoom(r.Context(), c, l)
		if websocket.CloseStatus(err) == websocket.StatusNormalClosure || websocket.CloseStatus(err) == websocket.StatusGoingAway {
			return
		}
		if err != nil {
			app.logger.Error("Failed to broadcast the newly created room", "remote_addr", r.RemoteAddr, "err", err)
			return
		}
	}
}

func (app *application) echoCreatedRoom(ctx context.Context, c *websocket.Conn, l *rate.Limiter) error {
	if err := l.Wait(context.Background()); err != nil {
		return err
	}

	var room data.Room

	if err := wsjson.Read(ctx, c, &room); err != nil {
		return err
	}
	app.logger.Info("create-room message received")

	if err := app.roomHub.broadcastTemplate(ctx, ui.MessageFragment(room.Name)); err != nil {
		return fmt.Errorf("Failed to render templ fragment: %w", err)
	}

	return nil
}
