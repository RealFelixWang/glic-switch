package cmd

import (
	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	buildTime = "unknown"
	jsonOutput bool
	dryRun     bool
)

var rootCmd = &cobra.Command{
	Use:   "glic-switch",
	Short: "Enable/disable Google Gemini in Chrome",
	Long: `glic-switch patches Chrome's Local State config to enable/disable
Google Gemini (Glic) feature. Chrome resets this config on every launch,
so glic-switch patches it before each start.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Preview changes without writing")
	rootCmd.Version = version
}
