package data

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/perepalacin/internal/validator"
)

type TicketEstimationScale int

const (
	Fibonacci TicketEstimationScale = iota
	TshirtSizes
)

func (s TicketEstimationScale) String() string {
	switch s {
	case Fibonacci:
		return "fibonacci"
	case TshirtSizes:
		return "tshirtsizes"
	default:
		return fmt.Sprintf("TicketEstimationScale(%d)", int(s))
	}
}

func (s TicketEstimationScale) MarshalJSON() ([]byte, error) {
	switch s {
	case Fibonacci, TshirtSizes:
		return json.Marshal(s.String())
	default:
		return nil, fmt.Errorf("invalid ticket estimation scale: %d", int(s))
	}
}

func (s *TicketEstimationScale) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("scale must be a JSON string: %w", err)
	}

	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "fibonacci":
		*s = Fibonacci
	case "tshirt_sizes":
		*s = TshirtSizes
	default:
		return fmt.Errorf("unknown ticket estimation scale: %q", raw)
	}

	return nil
}

type RoomStatus int

const (
	WaitingMembers RoomStatus = iota
	OnGoing
	Finished
)

func (rs RoomStatus) String() string {
	switch rs {
	case WaitingMembers:
		return "waiting_members"
	case OnGoing:
		return "on_going"
	case Finished:
		return "finished"
	default:
		return fmt.Sprintf("RoomStatus(%d)", int(rs))
	}
}

func (rs RoomStatus) MarshalJSON() ([]byte, error) {
	switch rs {
	case WaitingMembers, OnGoing, Finished:
		return json.Marshal(rs.String())
	default:
		return nil, fmt.Errorf("invalid room status: %d", int(rs))
	}
}

type CreateRoomRequest struct {
	Name       string                `json:"name"`
	Password   string                `json:"password"`
	VotingTime uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale      TicketEstimationScale `json:"scale,string"`
}

type JoinRoomRequest struct {
	Password string `json:"password"`
}

type Room struct {
	ID           uuid.UUID             `json:"id"`
	Name         string                `json:"name"`
	Password     string                `json:"password"`
	VotingTime   uint8                 `json:"votingTime,string"` // time to vote in seconds
	Scale        TicketEstimationScale `json:"scale,string"`
	Status       RoomStatus            `json:"status"`
	Participants []Participant         `json:"participants"`
	CreatedAt    time.Time             `json:"createdAt"`
	UpdatedAt    time.Time             `json:"updatedAt"`
	Tickets      []Ticket              `json:"tickets"`
}

func (room *Room) MarshalScale() (uint8, error) {
	var scale uint8
	switch room.Scale {
	default:
		scale = 0
	case TshirtSizes:
		scale = 1
	}
	return scale, nil
}

func ValidateRoom(v *validator.Validator, room *Room) {
	v.Check(room.Name != "", "name", "must be provided")
	v.Check(room.Password != "", "password", "must be provided")
	v.Check(room.VotingTime > 0, "votingTime", "must be greater than 0")
	v.Check(room.Scale >= 0, "scale", "must be greater than 0")
	v.Check(room.Scale <= 1, "scale", "must be lesser than 0")
}
