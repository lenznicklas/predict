package evaluation

package evaluation

import (
    "predict/data"
    "predict/models"
)

type BacktestResult struct {
    Matches int
    MSE     float64
    MAE     float64
}

func Backtest(
    matches []data.Match,
    config models.EloConfig,
    fromSeason string,
    toSeason string,
) BacktestResult {
    elo := models.NewElo(config)

    result := BacktestResult{}

    for _, match := range matches {
        if match.Season > toSeason {
            break
        }

        elo.PrepareMatch(match)

        expected := elo.ExpectedScore(
            match.HomeTeam,
            match.AwayTeam,
        )

        actual := models.ActualScore(
            match.HomeGoals,
            match.AwayGoals,
        )

        if match.Season >= fromSeason {
            diff := expected - actual

            result.MSE += diff * diff

            if diff < 0 {
                diff = -diff
            }

            result.MAE += diff
            result.Matches++
        }

        elo.Update(match)
    }

    if result.Matches > 0 {
        result.MSE /= float64(result.Matches)
        result.MAE /= float64(result.Matches)
    }

    return result
}
