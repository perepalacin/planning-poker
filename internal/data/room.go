package data

import "time"

type TicketEstimationScale int

const (
	Fibonacci TicketEstimationScale = iota
	TshirtSizes
)

type Room struct {
	Name       string                `json:"name"`
	VotingTime uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale      TicketEstimationScale `json:"scale,string"`
	createdAt  time.Time             `json:"-"`
}
