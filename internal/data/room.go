package data

import (
	"time"
	"uuid"

	"github.com/perepalacin/internal/validator"
)

type TicketEstimationScale int

const (
	Fibonacci TicketEstimationScale = iota
	TshirtSizes
)

type CreateRoomRequest struct {
	Name       string                `json:"name"`
	Password   string                `json:"password"`
	VotingTime uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale      TicketEstimationScale `json:"scale,string"`
}

type Room struct {
	ID         uuid.UUID             `json:"id"`
	Name       string                `json:"name"`
	Password   string                `json:"password"`
	VotingTime uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale      TicketEstimationScale `json:"scale,string"`
	CreatedAt  time.Time             `json:"createdAt"`
}

func ValidateRoom(v *validator.Validator, room *Room) {
	v.Check(room.Name != "", "name", "must be provided")
	v.Check(room.Password != "", "password", "must be provided")
	v.Check(room.VotingTime > 0, "votingTime", "must be greater than 0")
	v.Check(room.Scale >= 0, "scale", "must be greater than 0")
	v.Check(room.Scale <= 1, "scale", "must be lesser than 0")
}
