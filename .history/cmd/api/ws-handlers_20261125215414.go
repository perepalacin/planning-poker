package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/perepalacin/internal/data"
	"github.com/perepalacin/internal/ui"
	"golang.org/x/time/rate"
)

func (app *application) echoHandler(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("Failed to establish a websocket connection: %v", err)
	}
	defer c.CloseNow()

	l := rate.NewLimiter(rate.Every(time.Millisecond*100), 10)
	for {
		err = app.echo(c, l)
		if websocket.CloseStatus(err) == websocket.StatusNormalClosure || websocket.CloseStatus(err) == websocket.StatusGoingAway {
			return
		}
		if err != nil {
			log.Printf("Failed to echo with %v: %v", r.RemoteAddr, err)
			return
		}
	}
}

func (app *application) echo(c *websocket.Conn, l *rate.Limiter) error {
	if err := l.Wait(context.Background()); err != nil {
		return err
	}

	var message data.Message

	if err := wsjson.Read(context.Background(), c, &message); err != nil {
		return err
	}

	writeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	w, err := c.Writer(writeCt, websocket.MessageText)
	if err != nil {
		return fmt.Errof("Failed to get websocket writer: %w", err)
	}

	if err := ui.MessageFragment.(message.Message).Render(writeCtx, w); err != nil {
		return fmt.Errorf("Failed to render templ fragment: %w", err)
	}
	err := l.Wait(ctx)
	if err != nil {
		return err
	}

	typ, r, err := c.Reader(ctx)
	if err != nil {
		return err
	}

	w, err := c.Writer(ctx, typ)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, r)
	if err != nil {
		return fmt.Errorf("Failed to io.Copy: %v", err)
	}
	err = w.Close()
	return err
}
