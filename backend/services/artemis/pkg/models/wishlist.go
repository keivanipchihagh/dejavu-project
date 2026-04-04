package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Wishlist struct {
	Id        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewWishlist(email string) *Wishlist {
	return &Wishlist{
		Id:        uuid.New(),
		Email:     email,
		CreatedAt: time.Now(),
	}
}

func (w *Wishlist) String() string {
	return fmt.Sprintf("Wishlist{Id: %s, Email: %s, CreatedAt: %v}", w.Id, w.Email, w.CreatedAt)
}
