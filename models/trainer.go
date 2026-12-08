package models

import "predict/data"

func (e *Elo) PrepareMatch(match data.Match) {
	if e.FirstSeason == "" {
		e.FirstSeason = match.Season
	}

	if e.CurrentSeason != match.Season {
		if e.CurrentSeason != "" {
			e.NewSeason()
		}

		e.CurrentSeason = match.Season
	}

	rating := e.Config.InitialRating

	if match.Season != e.FirstSeason {
		rating = e.Config.PromotedRating
	}

	e.RegisterTeam(match.HomeTeam, rating)
	e.RegisterTeam(match.AwayTeam, rating)
}

func (e *Elo) Train(matches []data.Match) {
	for _, match := range matches {
		e.PrepareMatch(match)
		e.Update(match)
	}
}
