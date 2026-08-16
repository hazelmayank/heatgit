package tui

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/hazelmayank/heatgit/internal/gitstats"
	"github.com/hazelmayank/heatgit/internal/tui/msgs"
	"github.com/hazelmayank/heatgit/internal/tui/styles"
)

type StatsModel struct {
	spinner   spinner.Model
	repos     []string
	emails    []string
	since     time.Time
	until     time.Time
	counts    map[string]int
	remaining int
	total     int
	done      bool
}

func NewStatsModel(repos []string, emails []string, since, until time.Time) StatsModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = styles.Muted
	return StatsModel{
		spinner:   s,
		repos:     repos,
		emails:    emails,
		since:     since,
		until:     until,
		counts:    make(map[string]int, len(repos)),
		remaining: len(repos),
		total:     len(repos),
	}
}

func (m StatsModel) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.repos)+1)
	cmds = append(cmds, m.spinner.Tick)
	for _, repo := range m.repos {
		cmds = append(cmds, countRepoStatsCmd(repo, m.emails, m.since, m.until))
	}
	if len(m.repos) == 0 {
		cmds = append(cmds, func() tea.Msg { return msgs.AllStatsDoneMsg{} })
	}
	return tea.Batch(cmds...)
}

func (m StatsModel) Update(msg tea.Msg) (StatsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case msgs.RepoStatsMsg:
		if _, ok := m.counts[msg.Repo]; !ok {
			m.counts[msg.Repo] = msg.Count
			m.remaining--
		}
		if m.remaining <= 0 {
			m.done = true
			return m, func() tea.Msg { return msgs.AllStatsDoneMsg{} }
		}
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m StatsModel) View() string {
	done := m.total - m.remaining
	if done < 0 {
		done = 0
	}
	return fmt.Sprintf("%s Counting commits across %d repos... (%d/%d)", m.spinner.View(), m.total, done, m.total)
}

func countRepoStatsCmd(repo string, emails []string, since, until time.Time) tea.Cmd {
	return func() tea.Msg {
		count := gitstats.CountRepoInRange(emails, repo, since, until)
		return msgs.RepoStatsMsg{Repo: repo, Count: count}
	}
}
