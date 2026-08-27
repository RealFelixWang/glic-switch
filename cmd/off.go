package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/felix-wang/glic-switch/internal/chrome"
	"github.com/felix-wang/glic-switch/internal/config"
	"github.com/felix-wang/glic-switch/internal/platform"
)

var offCmd = &cobra.Command{
	Use:   "off",
	Short: "Disable Gemini and launch Chrome",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Stopping Chrome...")
		if err := chrome.Stop(); err != nil {
			fmt.Printf("Warning: %v\n", err)
		} else {
			fmt.Println("done")
		}

		path, err := platform.LocalStatePath()
		if err != nil {
			return err
		}

		fmt.Println("Disabling Gemini...")

		cfg, err := config.Read(path)
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}

		prefPaths, _ := platform.ProfilePreferencePaths()

		if dryRun {
			fmt.Println("[dry-run] Would disable Gemini config")
			return nil
		}

		config.Disable(cfg)
		_ = config.PatchProfilePreferences(prefPaths, false)
		fmt.Println("  ✅ removed glic config")
		fmt.Println("  ✅ restored variations to cn")

		if err := config.Write(path, cfg); err != nil {
			return fmt.Errorf("failed to write config: %w", err)
		}

		fmt.Println("\nStarting Chrome...")
		if err := chrome.Launch(); err != nil {
			return fmt.Errorf("failed to launch Chrome: %w", err)
		}
		fmt.Println("done")

		fmt.Println("\nGemini deactivated!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(offCmd)
}
