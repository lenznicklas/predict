package models

import (
	"math"
	"sort"
)

const INITIAL_ELO = 1500.0

type Elo struct {
	Ratings       map[string]float64
	History       map[string][]EloEntry
	K             float64
	HomeAdvantage float64
}

func NewElo() *Elo {
	return &Elo{
		Ratings:       make(map[string]float64),
		History:       make(map[string][]EloEntry),
		K:             20,
		HomeAdvantage: 65,
	}
}

func (e *Elo) GetRating(team string) float64 {
	rating, exists := e.Ratings[team]

	if !exists {
		e.Ratings[team] = INITIAL_ELO
		return INITIAL_ELO
	}

	return rating
}

func (e *Elo) ExpectedScore(home, away string) float64 {
	homeRating := e.GetRating(home) + e.HomeAdvantage
	awayRating := e.GetRating(away)

	return 1 / (1 + math.Pow(
		10,
		(awayRating-homeRating)/400,
	))
}

func ActualScore(homeGoals, awayGoals int) float64 {
	if homeGoals > awayGoals {
		return 1
	}
	if homeGoals == awayGoals {
		return 0.5
	}

	return 0
}

func (e *Elo) Update(
	home, away string,
	homeGoals, awayGoals int,
) {
	expected := e.ExpectedScore(home, away)
	actual := ActualScore(homeGoals, awayGoals)
	multiplier := GoalMultiplier(homeGoals, awayGoals)

	delta := e.K * multiplier * (actual - expected)

	e.Ratings[home] += delta
	e.Ratings[away] -= delta
}

type RankedTeam struct {
	Name   string
	Rating float64
}

func (e *Elo) Ranking() []RankedTeam {
	teams := make([]RankedTeam, 0, len(e.Ratings))

	for name, rating := range e.Ratings {
		teams = append(teams, RankedTeam{
			Name:   name,
			Rating: rating,
		})
	}

	sort.Slice(teams, func(i, j int) bool {
		if teams[i].Rating == teams[j].Rating {
			return teams[i].Name < teams[j].Name
		}

		return teams[i].Rating > teams[j].Rating
	})

	return teams
}

func GoalMultiplier(homeGoals, awayGoals int) float64 {
	diff := math.Abs(float64(homeGoals - awayGoals))

	switch {
	case diff <= 1:
		return 1
	case diff == 2:
		return 1.5
	default:
		return (11 + diff) / 8
	}
}
