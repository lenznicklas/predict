package main

import (
	"fmt"
	"log"
	"predict/data"
	"predict/evaluation"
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

	elo := models.NewElo(models.DefaultEloConfig())

	elo.Train(matches)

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

	result := evaluation.Backtest(
		matches,
		models.DefaultEloConfig(),
		"2015-2016",
		"2022-2023",
	)

	fmt.Printf("Matches: %d\n", result.Matches)
	fmt.Printf("MSE: %.6f\n", result.MSE)
	fmt.Printf("MAE: %.6f\n", result.MAE)

}
