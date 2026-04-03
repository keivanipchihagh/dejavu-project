package models

import (
	"fmt"
)

type Indicator struct {
	Id          string           `json:"id"`
	Name        string           `json:"name"`
	Acronym     string           `json:"acronym"`
	Description string           `json:"description"`
	Category    string           `json:"category"`
	Tags        []string         `json:"tags"`
	Parameters  []ParameterField `json:"parameters"`
}

func (i Indicator) String() string {
	return fmt.Sprintf("Indicator{Id: %s, Name: %s}", i.Id, i.Name)
}
