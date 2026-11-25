package data

import (
	"github.com/perepalacin/internal/validator"
)

type Message struct {
	Message string `json:"message"`
}

func ValidateMessage(v *validator.Validator, message *Message) {

}
