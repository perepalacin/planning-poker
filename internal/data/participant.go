package data

import (
	"github.com/perepalacin/internal/validator"
)

type Participant struct {
	user    User
	IsAdmin bool `json:"isAdming"`
}

func ValidateParticipant(v *validator.Validator, room *Room) {
	v.Check(room.Name != "", "name", "must be provided")
}
