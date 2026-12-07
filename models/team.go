package models

type Team struct {
	Name         string
	Elo          float64
	Games        int
	Wins         int
	Draws        int
	Losses       int
	GoalsFor     int
	GoalsAgainst int
	Points       int
}
