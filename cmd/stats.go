/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/hazelmayank/heatgit/internal/store"
	"github.com/hazelmayank/heatgit/internal/tui"
	"github.com/spf13/cobra"
)

var emails []string
var since string
var until string
var months int

func parseDate(raw string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", raw, time.Local)
}

func buildRange() (time.Time, time.Time, error) {
	var untilDate time.Time
	var err error

	if until == "" {
		untilDate = time.Now()
	} else {
		untilDate, err = parseDate(until)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid --until date %q, expected YYYY-MM-DD", until)
		}
	}

	if since != "" && months != 6 {
		return time.Time{}, time.Time{}, fmt.Errorf("use either --since or --months, not both")
	}

	var sinceDate time.Time
	if since != "" {
		sinceDate, err = parseDate(since)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid --since date %q, expected YYYY-MM-DD", since)
		}
	} else {
		if months <= 0 {
			return time.Time{}, time.Time{}, fmt.Errorf("--months must be greater than 0")
		}
		sinceDate = untilDate.AddDate(0, -months, 0)
	}

	sinceDate = time.Date(sinceDate.Year(), sinceDate.Month(), sinceDate.Day(), 0, 0, 0, 0, time.Local)
	untilDate = time.Date(untilDate.Year(), untilDate.Month(), untilDate.Day(), 0, 0, 0, 0, time.Local)

	if sinceDate.After(untilDate) {
		return time.Time{}, time.Time{}, fmt.Errorf("--since must be before or equal to --until")
	}

	return sinceDate, untilDate, nil
}

func normalizeEmails(raw []string) []string {
	uniq := make(map[string]struct{})
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		for _, token := range strings.Split(part, ",") {
			email := strings.TrimSpace(token)
			if email == "" {
				continue
			}
			if _, ok := uniq[email]; ok {
				continue
			}
			uniq[email] = struct{}{}
			out = append(out, email)
		}
	}
	return out
}

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show local git contribution statistics",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		normalized := normalizeEmails(emails)
		if len(normalized) == 0 {
			return fmt.Errorf("at least one --email is required")
		}
		emails = normalized
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		repos := store.Read()
		if len(repos) == 0 {
			fmt.Println("No repositories found. Run `heatgit scan <path>` first.")
			return
		}

		sinceDate, untilDate, err := buildRange()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		model := tui.NewStatsAppModel(repos, emails, sinceDate, untilDate)
		p := tea.NewProgram(model)
		if _, err := p.Run(); err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func init() {
	statsCmd.Flags().StringSliceVar(&emails, "email", nil, "Email(s) to filter commits; repeat flag or pass comma-separated values")
	statsCmd.Flags().StringVar(&since, "since", "", "Start date (YYYY-MM-DD)")
	statsCmd.Flags().StringVar(&until, "until", "", "End date (YYYY-MM-DD), defaults to today")
	statsCmd.Flags().IntVar(&months, "months", 6, "Range length in months when --since is not provided")
	rootCmd.AddCommand(statsCmd)
}
