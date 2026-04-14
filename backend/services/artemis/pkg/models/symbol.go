package models

import "fmt"

type Symbol struct {
	Id      int64  `json:"id"`
	Acronym string `json:"acronym"`
	Name    string `json:"name"`
}

func (s *Symbol) String() string {
	return fmt.Sprintf("Symbol{Id: %d, Name: %s}", s.Id, s.Name)
}
