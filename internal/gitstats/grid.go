package gitstats

import "time"

const daysInWeek = 7

func startOfWeekSunday(t time.Time) time.Time {
	y, m, d := t.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	return day.AddDate(0, 0, -int(day.Weekday()))
}

func endOfWeekSaturday(t time.Time) time.Time {
	start := startOfWeekSunday(t)
	return start.AddDate(0, 0, 6)
}

func BuildGrid(commits map[string]int, since, until time.Time) ([][]int, time.Time) {
	start := startOfWeekSunday(since)
	end := endOfWeekSaturday(until)
	totalDays := int(end.Sub(start).Hours()/24) + 1
	weeks := totalDays / daysInWeek

	grid := make([][]int, weeks)
	for week := 0; week < weeks; week++ {
		grid[week] = make([]int, daysInWeek)
	}

	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		dayIndex := int(day.Sub(start).Hours() / 24)
		week := dayIndex / daysInWeek
		weekday := int(day.Weekday())

		if day.Before(since) || day.After(until) {
			continue
		}
		grid[week][weekday] = commits[dateKey(day)]
	}

	return grid, start
}
