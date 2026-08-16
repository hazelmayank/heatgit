package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/hazelmayank/heatgit/internal/tui/msgs"
)

type phase int

const (
	phaseScan phase = iota
	phaseStats
	phaseDashboard
)

type AppModel struct {
	phase      phase
	scan       ScanModel
	stats      StatsModel
	dashboard  DashboardModel
	quitOnDone bool
}

func NewScanAppModel(path string) AppModel {
	return AppModel{
		phase:      phaseScan,
		scan:       NewScanModel(path),
		quitOnDone: true,
	}
}

func NewStatsAppModel(repos []string, emails []string, since, until time.Time) AppModel {
	return AppModel{
		phase:      phaseStats,
		stats:      NewStatsModel(repos, emails, since, until),
		quitOnDone: false,
	}
}

func (m AppModel) Init() tea.Cmd {
	switch m.phase {
	case phaseScan:
		return m.scan.Init()
	case phaseStats:
		return m.stats.Init()
	case phaseDashboard:
		return m.dashboard.Init()
	default:
		return nil
	}
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	switch m.phase {
	case phaseScan:
		next, cmd := m.scan.Update(msg)
		m.scan = next
		if _, ok := msg.(msgs.ScanDoneMsg); ok && m.quitOnDone {
			return m, tea.Quit
		}
		return m, cmd

	case phaseStats:
		next, cmd := m.stats.Update(msg)
		m.stats = next
		if _, ok := msg.(msgs.AllStatsDoneMsg); ok {
			m.dashboard = NewDashboardModel(m.stats.repos, m.stats.counts, m.stats.emails, m.stats.since, m.stats.until)
			m.phase = phaseDashboard
			return m, nil
		}
		return m, cmd

	case phaseDashboard:
		next, cmd := m.dashboard.Update(msg)
		m.dashboard = next
		return m, cmd
	}

	return m, nil
}

func (m AppModel) View() tea.View {
	switch m.phase {
	case phaseScan:
		return tea.NewView(m.scan.View())
	case phaseStats:
		return tea.NewView(m.stats.View())
	case phaseDashboard:
		return tea.NewView(m.dashboard.View())
	default:
		return tea.NewView("")
	}
}

func (m AppModel) ScannedRepos() []string {
	return append([]string{}, m.scan.found...)
}
