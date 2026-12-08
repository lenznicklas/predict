package models

import (
	"math"
	"predict/data"
	"sort"
)

const INITIAL_ELO = 1500.0

type Elo struct {
	Ratings       map[string]float64
	History       map[string][]EloEntry
	Config        EloConfig
	CurrentSeason string
	FirstSeason   string
}

func NewElo(config EloConfig) *Elo {
	return &Elo{
		Ratings: make(map[string]float64),
		History: make(map[string][]EloEntry),
		Config:  config,
	}
}

func (e *Elo) Update(match data.Match) {
	home := match.HomeTeam
	away := match.AwayTeam

	expected := e.ExpectedScore(home, away)
	actual := ActualScore(match.HomeGoals, match.AwayGoals)

	multiplier := 1.0

	if e.Config.UseGoalMultiplier {
		multiplier = GoalMultiplier(
			match.HomeGoals,
			match.AwayGoals,
		)
	}

	delta := e.Config.K * multiplier * (actual - expected)

	e.Ratings[home] += delta
	e.Ratings[away] -= delta

	e.History[home] = append(e.History[home], EloEntry{
		Date:     match.Date,
		Season:   match.Season,
		Rating:   e.Ratings[home],
		Change:   delta,
		Opponent: away,
	})

	e.History[away] = append(e.History[away], EloEntry{
		Date:     match.Date,
		Season:   match.Season,
		Rating:   e.Ratings[away],
		Change:   -delta,
		Opponent: home,
	})
}

func (e *Elo) GetRating(team string) float64 {
	rating, exists := e.Ratings[team]

	if !exists {
		e.Ratings[team] = e.Config.InitialRating
		e.Ratings[team] = rating
	}

	return rating
}

func (e *Elo) ExpectedScore(home, away string) float64 {
	homeRating := e.GetRating(home) + e.Config.HomeAdvantage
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
