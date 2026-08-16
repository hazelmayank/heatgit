package tui

import (
	"fmt"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/hazelmayank/heatgit/internal/scanner"
	"github.com/hazelmayank/heatgit/internal/tui/msgs"
	"github.com/hazelmayank/heatgit/internal/tui/styles"
)

type repoStreamMsg struct {
	repo string
	ch   <-chan string
	done bool
}

type ScanModel struct {
	spinner spinner.Model
	path    string
	found   []string
	done    bool
	err     error
}

func NewScanModel(path string) ScanModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = styles.Muted
	return ScanModel{
		spinner: s,
		path:    path,
		found:   []string{},
	}
}

func (m ScanModel) Init() tea.Cmd {
	ch := make(chan string)
	start := func() tea.Msg {
		go scanner.ScanStream(m.path, ch)
		return nil
	}
	return tea.Batch(m.spinner.Tick, start, waitForNextRepoCmd(ch))
}

func (m ScanModel) Update(msg tea.Msg) (ScanModel, tea.Cmd) {
	switch msg := msg.(type) {
	case repoStreamMsg:
		if msg.done {
			m.done = true
			return m, func() tea.Msg { return msgs.ScanDoneMsg(m.found) }
		}
		m.found = append(m.found, msg.repo)
		return m, waitForNextRepoCmd(msg.ch)
	case msgs.ScanDoneMsg:
		m.done = true
		return m, nil
	case msgs.ErrMsg:
		m.err = error(msg)
		m.done = true
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m ScanModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("scan failed: %v", m.err)
	}

	header := fmt.Sprintf("%s Scanning %s...\n\n", m.spinner.View(), m.path)
	if m.done {
		header = "Scan complete.\n\n"
	}

	body := "Found so far:\n"
	if len(m.found) == 0 {
		body += styles.Muted.Render("(no repos found)")
	} else {
		for _, repo := range m.found {
			body += "\n" + styles.Selected.Render("→") + " " + repo
		}
	}

	footer := fmt.Sprintf("\n\n%d repos found", len(m.found))
	return header + body + footer
}

func waitForNextRepoCmd(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		repo, ok := <-ch
		if !ok {
			return repoStreamMsg{ch: ch, done: true}
		}
		return repoStreamMsg{repo: repo, ch: ch}
	}
}
