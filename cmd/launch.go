package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/felix-wang/glic-switch/internal/chrome"
)

var launchCmd = &cobra.Command{
	Use:   "launch",
	Short: "Launch Chrome without changing config",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting Chrome...")
		if err := chrome.Launch(); err != nil {
			return fmt.Errorf("failed to launch Chrome: %w", err)
		}
		fmt.Println("done")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(launchCmd)
}
