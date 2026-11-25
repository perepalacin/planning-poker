package data

import (
	"github.com/perepalacin/internal/validator"
)

type Message struct {
	Message string `json:"message"`
}

func ValidateMessage(v *validator.Validator, message *Message) {
	v.Check(message.Message != "", "message", "Must be provided")
}
