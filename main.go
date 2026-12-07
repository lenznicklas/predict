package main

import (
	"fmt"
	"log"
	"predict/data"
	"predict/models"
)

func main() {
	seasons, err := data.LoadAllCSVs()
	if err != nil {
		log.Fatal(err)
	}

	matches, err := data.ParseMatches(seasons)
	if err != nil {
		log.Fatal(err)
	}

	elo := models.NewElo()

	for _, match := range matches {
		elo.Update(
			match.HomeTeam,
			match.AwayTeam,
			match.HomeGoals,
			match.AwayGoals,
		)
	}

	fmt.Println("Matches:", len(matches))
	fmt.Println("Teams:", len(elo.Ratings))

	for i, team := range elo.Ranking() {
		fmt.Printf(
			"%2d. %-25s %.2f\n",
			i+1,
			team.Name,
			team.Rating,
		)
	}
}
