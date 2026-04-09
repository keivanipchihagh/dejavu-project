package models

import (
	"fmt"
	"time"
)

type User struct {
	Id           int64     `json:"id"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	CreatedAt    time.Time `json:"created_at"`
}

func NewUser(firstName, lastName, email, passwordHash string) *User {
	return &User{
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
