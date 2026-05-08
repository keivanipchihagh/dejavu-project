package models

import (
	"fmt"
	"math/rand/v2"
	"time"
)

type Wishlist struct {
	Id        int32     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewWishlist(email string) *Wishlist {
	return &Wishlist{
		Id:        rand.Int32(),
		Email:     email,
		CreatedAt: time.Now(),
	}
}

func (w *Wishlist) String() string {
	return fmt.Sprintf("Wishlist{Id: %d, Email: %s, CreatedAt: %v}", w.Id, w.Email, w.CreatedAt)
}
