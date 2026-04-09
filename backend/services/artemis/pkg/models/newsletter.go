package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Newsletter struct {
	Id        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewNewsletter(email string) *Newsletter {
	return &Newsletter{
		Id:        uuid.New(),
		Email:     email,
		CreatedAt: time.Now(),
	}
}

func (n *Newsletter) String() string {
	return fmt.Sprintf("Newsletter{Id: %s, Email: %s, CreatedAt: %v}", n.Id, n.Email, n.CreatedAt)
}
