package models

import "time"

type EloEntry struct {
	Date     time.Time
	Season   string
	Rating   float64
	Change   float64
	Opponent string
}
