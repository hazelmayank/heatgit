package tui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/hazelmayank/heatgit/internal/gitstats"
	"github.com/hazelmayank/heatgit/internal/tui/styles"
)

type DashboardModel struct {
	repos  []string
	counts map[string]int
	emails []string
	since  time.Time
	until  time.Time
	cursor int
	width  int
	height int
}

func NewDashboardModel(repos []string, counts map[string]int, emails []string, since, until time.Time) DashboardModel {
	ordered := append([]string{}, repos...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if counts[ordered[i]] == counts[ordered[j]] {
			return ordered[i] < ordered[j]
		}
		return counts[ordered[i]] > counts[ordered[j]]
	})

	return DashboardModel{
		repos:  ordered,
		counts: counts,
		emails: emails,
		since:  since,
		until:  until,
	}
}

func (m DashboardModel) Init() tea.Cmd { return nil }

func (m DashboardModel) Update(msg tea.Msg) (DashboardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.repos)-1 {
				m.cursor++
			}
		}
	}
	return m, nil
}

func (m DashboardModel) View() string {
	if len(m.repos) == 0 {
		return "No repositories to render."
	}

	left := m.viewRepoList()
	right := m.viewHeatmap()
	row := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	header := styles.Title.Render("heatgit")
	return header + "\n" + row + "\n" + styles.Muted.Render("[↑↓] navigate  [q] quit")
}

func (m DashboardModel) viewRepoList() string {
	var b strings.Builder
	b.WriteString(styles.Title.Render("REPOS") + "\n\n")
	for i, repo := range m.repos {
		prefix := "  "
		line := fmt.Sprintf("%s %-24s %4d", prefix, filepath.Base(repo), m.counts[repo])
		if i == m.cursor {
			line = styles.Selected.Render("> " + fmt.Sprintf("%-24s %4d", filepath.Base(repo), m.counts[repo]))
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	return styles.PaneBorder.Padding(1, 2).Width(38).Render(strings.TrimRight(b.String(), "\n"))
}

func (m DashboardModel) viewHeatmap() string {
	repo := m.repos[m.cursor]
	commits := gitstats.Collect(m.emails, []string{repo}, m.since, m.until)
	grid, start := gitstats.BuildGrid(commits, m.since, m.until)
	total := 0
	for _, c := range commits {
		total += c
	}

	max := maxGridCount(grid)
	var b strings.Builder
	b.WriteString(styles.Title.Render("HEATMAP") + " — " + filepath.Base(repo) + "\n\n")
	b.WriteString("    " + monthHeader(start, len(grid)) + "\n")

	dayLabels := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	for day := 0; day < 7; day++ {
		b.WriteString(dayLabels[day] + " ")
		for week := 0; week < len(grid); week++ {
			level := levelForCount(grid[week][day], max)
			b.WriteString(heatCell(level))
			b.WriteString(" ")
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("%d commits · %s to %s", total, m.since.Format("2006-01-02"), m.until.Format("2006-01-02")))
	return styles.PaneBorder.Padding(1, 2).Render(strings.TrimRight(b.String(), "\n"))
}

func heatCell(level int) string {
	const cell = "■"
	switch level {
	case 1:
		return styles.HeatLow.Render(cell)
	case 2:
		return styles.HeatMid.Render(cell)
	case 3:
		return styles.HeatHigh.Render(cell)
	case 4:
		return styles.HeatPeak.Render(cell)
	default:
		return styles.HeatNone.Render(cell)
	}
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

func maxGridCount(grid [][]int) int {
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

func monthHeader(start time.Time, weeks int) string {
	if weeks <= 0 {
		return ""
	}
	header := []rune(strings.Repeat(" ", weeks*2))
	var prev time.Month
	for col := 0; col < weeks; col++ {
		weekDate := start.AddDate(0, 0, col*7)
		if col == 0 || weekDate.Month() != prev {
			label := weekDate.Format("Jan")
			pos := col * 2
			for i, r := range label {
				if pos+i >= len(header) {
					break
				}
				header[pos+i] = r
			}
		}
		prev = weekDate.Month()
	}
	return string(header)
}
