package models

import "time"

type Symbol struct {
	Id        int32     `json:"id"`
	Name      string    `json:"symbol"`
	CreatedAt time.Time `json:"created_at"`
}
