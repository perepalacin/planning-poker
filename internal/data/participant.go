package data

import (
	"uuid"

	"github.com/perepalacin/internal/validator"
)

type Participant struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	IsAdmin bool      `json:"isAdming"`
}

func ValidateParticipant(v *validator.Validator, room *Room) {
	v.Check(room.Name != "", "name", "must be provided")
}
