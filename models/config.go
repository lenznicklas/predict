package models

type EloConfig struct {
	InitialRating     float64
	PromotedRating    float64
	K                 float64
	HomeAdvantage     float64
	SeasonRetention   float64
	UseGoalMultiplier bool
}

func DefaultEloConfig() EloConfig {
	return EloConfig{
		InitialRating:     1500,
		PromotedRating:    1400,
		K:                 20,
		HomeAdvantage:     65,
		SeasonRetention:   0.85,
		UseGoalMultiplier: true,
	}
}
