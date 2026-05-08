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

// NewUser builds a fresh user with a randomly assigned positive int32 id.
// The id is generated client-side rather than relying on the SERIAL default
// because the generic repo always emits id in the INSERT column list.
func NewUser(firstName, lastName, email, passwordHash string) *User {
	return &User{
		Id:           rand.Int32N(1<<31-1) + 1,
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
