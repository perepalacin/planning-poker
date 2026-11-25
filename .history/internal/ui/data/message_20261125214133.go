package data

import "errors"

type Message struct {
	message string `json:"message"`
}

var ErrInvalidMessageFormat = errors.New("Invalid message format")
