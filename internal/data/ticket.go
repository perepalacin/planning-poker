package data

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/perepalacin/internal/validator"
)

type TicketState int

const (
	Pending TicketState = iota
	ReadyToEstimate
	Estimated
)

func (t TicketState) String() string {
	switch t {
	case Pending:
		return "pending"
	case ReadyToEstimate:
		return "ready_to_estimate"
	case Estimated:
		return "estimated"
	default:
		return fmt.Sprintf("TicketState(%d)", int(t))
	}
}

func (t TicketState) MarshalJSON() ([]byte, error) {
	switch t {
	case Pending, ReadyToEstimate, Estimated:
		return json.Marshal(t.String())
	default:
		return nil, fmt.Errorf("invalid ticket state: %d", int(t))
	}
}

func (s *TicketState) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("state must be a JSON string: %w", err)
	}

	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pending":
		*s = Pending
	case "ready_to_estimate":
		*s = ReadyToEstimate
	case "estimated":
		*s = Estimated
	default:
		return fmt.Errorf("unknown ticket status: %q", raw)
	}
	return nil
}

type TicketEstimation struct {
	User       User `json:"user"`
	Estimation int  `json:"estimation,string"`
}

type Ticket struct {
	Url                    string             `json:"url"`
	State                  TicketState        `json:"state,string"`
	PlayersEstimating      int                `json:"playersEstimating"`
	PlayersReadyToEstimate int                `json:"playersReadyToEstimate"`
	Estimations            []TicketEstimation `json:"estimations"`
}

type CreateTicketRequest struct {
	Url string `json:"url"`
}

type EstimateTicketRequest struct {
	Estimation int `json:"estimation,string"`
}

func ValidateCreateTicketRequest(v *validator.Validator, ticket *CreateTicketRequest) {
	v.Check(ticket.Url != "", "url", "must be provided")
}
