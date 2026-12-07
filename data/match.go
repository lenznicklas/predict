package data

import "time"

type Match struct {
	Date      time.Time
	Season    string
	HomeTeam  string
	AwayTeam  string
	HomeGoals int
	AwayGoals int
}
