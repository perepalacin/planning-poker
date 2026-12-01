package data

import (
	"github.com/perepalacin/internal/validator"
)

type Participant struct {
	User    User `json:"user"`
	IsAdmin bool `json:"isAdming"`
}

func ValidateParticipant(v *validator.Validator, room *Room) {
	v.Check(room.Name != "", "name", "must be provided")
}
