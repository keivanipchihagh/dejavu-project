package models

import "fmt"

type Interval struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Seconds  int64  `json:"seconds"`
	ParentId string `json:"parent_id"`
}

func (i *Interval) String() string {
	return fmt.Sprintf("Interval{Id: %s, Name: %s, ParentId: %s}", i.Id, i.Name, i.ParentId)
}
