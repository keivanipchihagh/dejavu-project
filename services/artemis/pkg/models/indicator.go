package models

type Indicator struct {
	Id          string   `json:"id"`
	Name        string   `json:"name"`
	Acronym     string   `json:"acronym"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Parameters  any      `json:"parameters"`
}
