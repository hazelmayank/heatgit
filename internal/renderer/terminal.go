package renderer

import (
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

const (
	resetColor = "\x1b[0m"
	cellSymbol = "■"
)

var heatColors = []string{
	"\x1b[38;2;44;38;43m",   // none
	"\x1b[38;2;92;38;52m",   // low
	"\x1b[38;2;134;48;74m",  // mid
	"\x1b[38;2;175;60;95m",  // high
	"\x1b[38;2;214;76;117m", // very high
}

func maxCount(grid [][]int) int {
	max := 0
	for _, week := range grid {
		for _, count := range week {
			if count > max {
				max = count
			}
		}
	}
	return max
}

func levelForCount(count, max int) int {
	if count == 0 || max == 0 {
		return 0
	}

	ratio := float64(count) / float64(max)
	switch {
	case ratio <= 0.25:
		return 1
	case ratio <= 0.50:
		return 2
	case ratio <= 0.75:
		return 3
	default:
		return 4
	}
}

func startOfWeekSunday(t time.Time) time.Time {
	y, m, d := t.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	return day.AddDate(0, 0, -int(day.Weekday()))
}

func monthHeader(start time.Time, weeks int) string {
	if weeks <= 0 {
		return ""
	}

	width := weeks * 2
	header := []rune(strings.Repeat(" ", width))

	var prevMonth time.Month
	for col := 0; col < weeks; col++ {
		weekDate := start.AddDate(0, 0, 7*col)
		if col == 0 || weekDate.Month() != prevMonth {
			label := weekDate.Format("Jan")
			pos := col * 2
			for i, r := range label {
				idx := pos + i
				if idx >= len(header) {
					break
				}
				header[idx] = r
			}
		}
		prevMonth = weekDate.Month()
	}

	return string(header)
}

func RenderGrid(grid [][]int) {
	RenderGridFrom(grid, startOfWeekSunday(time.Now()).AddDate(0, 0, -7*(len(grid)-1)))
}

func RenderGridFrom(grid [][]int, start time.Time) {
	if len(grid) == 0 {
		return
	}

	grid, start = clampGridToTerminal(grid, start)

	max := maxCount(grid)
	weeks := len(grid)

	fmt.Printf("    %s\n", monthHeader(start, weeks))

	dayLabels := []string{"   ", "Mon", "   ", "Wed", "   ", "Fri", "   "}

	for day := 0; day < 7; day++ {
		fmt.Printf("%s ", dayLabels[day])

		for week := 0; week < len(grid); week++ {
			level := levelForCount(grid[week][day], max)
			fmt.Printf("%s%s%s ", heatColors[level], cellSymbol, resetColor)
		}

		fmt.Println()
	}

	fmt.Printf("\n    Less ")
	for i := 0; i < len(heatColors); i++ {
		fmt.Printf("%s%s%s ", heatColors[i], cellSymbol, resetColor)
	}
	fmt.Println("More")
}

func clampGridToTerminal(grid [][]int, start time.Time) ([][]int, time.Time) {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		width = 80
	}

	// label (4 incl space) + 2 chars per week (cell + space)
	available := width - 4
	if available <= 0 {
		return grid, start
	}

	maxWeeks := available / 2
	if maxWeeks <= 0 || len(grid) <= maxWeeks {
		return grid, start
	}

	startOffset := len(grid) - maxWeeks
	return grid[startOffset:], start.AddDate(0, 0, 7*startOffset)
}
