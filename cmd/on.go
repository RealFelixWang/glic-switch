package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/felix-wang/glic-switch/internal/chrome"
	"github.com/felix-wang/glic-switch/internal/config"
	"github.com/felix-wang/glic-switch/internal/platform"
)

var onCmd = &cobra.Command{
	Use:   "on",
	Short: "Enable Gemini and launch Chrome",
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

		fmt.Println("Enabling Gemini...")

		cfg, err := config.Read(path)
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}

		prefPaths, _ := platform.ProfilePreferencePaths()

		if dryRun {
			fmt.Println("[dry-run] Would enable Gemini config")
			return nil
		}

		config.Enable(cfg)
		_ = config.PatchProfilePreferences(prefPaths, true)
		printEnableStatus(cfg)

		if err := config.Write(path, cfg); err != nil {
			return fmt.Errorf("failed to write config: %w", err)
		}

		fmt.Println("\nStarting Chrome...")
		if err := chrome.Launch(
			"--variations-override-country=us",
			"--enable-features=Glic,GlicMultiWindow,GlicLauncher,GlicRolloutEligibility",
		); err != nil {
			return fmt.Errorf("failed to launch Chrome: %w", err)
		}
		fmt.Println("done")

		fmt.Println("\nGemini activated!")
		return nil
	},
}

func printEnableStatus(cfg *config.Config) {
	printField("launcher_enabled", cfg.Glic != nil && cfg.Glic.LauncherEnabled)
	printField("multi_instance", cfg.Glic != nil && cfg.Glic.MultiInstanceEnabledByTier)
	printField("variations_country", cfg.Browser != nil && cfg.Browser.VariationsCountry == "us")
	printField("safe_seed_permanent", cfg.VariationsSafeSeedPermanentConsistency == "us")
	printField("safe_seed_session", cfg.VariationsSafeSeedSessionConsistency == "us")
}

func printField(name string, ok bool) {
	if ok {
		fmt.Printf("  ✅ %s\n", name)
	} else {
		fmt.Printf("  ❌ %s\n", name)
	}
}

func init() {
	rootCmd.AddCommand(onCmd)
}
