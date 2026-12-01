package data

import (
	"time"
	"uuid"

	"github.com/perepalacin/internal/validator"
)

type CreateUserRequest struct {
	Name string `json:"name"`
}

type User struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func ValidateUser(v *validator.Validator, u *User) {
	v.Check(u.Name != "", "name", "must be provided")
}
