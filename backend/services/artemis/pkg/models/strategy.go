package models

import "fmt"

type Strategy struct {
	Id          string           `json:"id"`
	Name        string           `json:"name"`
	Acronym     string           `json:"acronym"`
	Description string           `json:"description"`
	Category    string           `json:"category"`
	Tags        []string         `json:"tags"`
	Parameters  []ParameterField `json:"parameters"`
}

func (i Strategy) String() string {
	return fmt.Sprintf("Strategy{Id: %s, Name: %s}", i.Id, i.Name)
}
