package models

func (e *Elo) NewSeason() {
	for team, rating := range e.Ratings {
		e.Ratings[team] = e.Config.InitialRating +
			(rating-e.Config.InitialRating)*
				e.Config.SeasonRetention
	}
}

func (e *Elo) RegisterTeam(team string, rating float64) {
	if _, exists := e.Ratings[team]; !exists {
		e.Ratings[team] = rating
	}
}
