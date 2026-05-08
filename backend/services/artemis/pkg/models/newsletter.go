package models

import (
	"fmt"
	"math/rand/v2"
	"time"
)

type Newsletter struct {
	Id        int32     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewNewsletter(email string) *Newsletter {
	return &Newsletter{
		Id:        rand.Int32(),
		Email:     email,
		CreatedAt: time.Now(),
	}
}

func (n *Newsletter) String() string {
	return fmt.Sprintf("Newsletter{Id: %d, Email: %s, CreatedAt: %v}", n.Id, n.Email, n.CreatedAt)
}
