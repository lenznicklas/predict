package data

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

func ParseMatches(seasons map[string][][]string) ([]Match, error) {
	var matches []Match

	for season, records := range seasons {
		if len(records) == 0 {
			continue
		}

		columns := make(map[string]int)

		for i, name := range records[0] {
			columns[strings.TrimSpace(name)] = i
		}

		required := []string{
			"Date", "HomeTeam", "AwayTeam", "FTHG", "FTAG",
		}

		for _, name := range required {
			if _, ok := columns[name]; !ok {
				return nil, fmt.Errorf(
					"%s: missing column %s", season, name,
				)
			}
		}

		for _, row := range records[1:] {
			get := func(name string) string {
				i := columns[name]

				if i >= len(row) {
					return ""
				}

				return strings.TrimSpace(row[i])
			}

			home := get("HomeTeam")
			away := get("AwayTeam")

			if home == "" || away == "" {
				continue
			}

			hg, errH := strconv.Atoi(get("FTHG"))
			ag, errA := strconv.Atoi(get("FTAG"))

			if errH != nil || errA != nil || hg < 0 || ag < 0 {
				continue
			}

			date, err := ParseDate(get("Date"))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", season, err)
			}

			matches = append(matches, Match{
				Date:      date,
				Season:    season,
				HomeTeam:  home,
				AwayTeam:  away,
				HomeGoals: hg,
				AwayGoals: ag,
			})
		}
	}

	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].Date.Before(matches[j].Date)
	})

	return matches, nil
}

func ParseDate(value string) (time.Time, error) {
	layouts := []string{
		"02/01/2006",
		"02/01/06",
	}

	for _, layout := range layouts {
		date, err := time.Parse(layout, value)

		if err == nil {
			return date, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid date: %s", value)
}
