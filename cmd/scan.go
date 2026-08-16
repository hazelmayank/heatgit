/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/hazelmayank/heatgit/internal/store"
	"github.com/hazelmayank/heatgit/internal/tui"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan folders for Git repositories",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		model := tui.NewScanAppModel(args[0])
		p := tea.NewProgram(model)
		finalModel, err := p.Run()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		app, ok := finalModel.(tui.AppModel)
		if !ok {
			return
		}
		repos := app.ScannedRepos()
		store.Add(repos)
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
