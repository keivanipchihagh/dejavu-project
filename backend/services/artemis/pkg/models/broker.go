package models

import "fmt"

type Broker struct {
	Id      int32  `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

func (b *Broker) String() string {
	return fmt.Sprintf("Broker{Id: %d, Name: %s}", b.Id, b.Name)
}
