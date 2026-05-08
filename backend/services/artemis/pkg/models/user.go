package models

import (
	"fmt"
	"math/rand/v2"
	"time"
)

type User struct {
	Id           int32     `json:"id"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewUser creates a new User instance.
func NewUser(firstName, lastName, email, passwordHash string) *User {
	return &User{
		Id:           rand.Int32(),
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
}

func (u *User) String() string {
	return fmt.Sprintf("User{Id: %d, Email: %s, CreatedAt: %v}", u.Id, u.Email, u.CreatedAt)
}
