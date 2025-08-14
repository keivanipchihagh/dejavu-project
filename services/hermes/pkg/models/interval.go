package models

import "time"

type Interval struct {
	Name     string        `json:"name"`
	Duration time.Duration `json:"duration"`
}
