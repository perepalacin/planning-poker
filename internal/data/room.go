package data

import (
	"time"
	"uuid"
)

type TicketEstimationScale int

const (
	Fibonacci TicketEstimationScale = iota
	TshirtSizes
)

type CreateRoomRequest struct {
	Name       string                `json:"name"`
	VotingTime uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale      TicketEstimationScale `json:"scale,string"`
}

type Room struct {
	ID         uuid.UUID             `json:"id"`
	Name       string                `json:"name"`
	VotingTime uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale      TicketEstimationScale `json:"scale,string"`
	CreatedAt  time.Time             `json:"createdAt"`
}
