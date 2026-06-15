// cmd/status.go
package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/felix-wang/glic-switch/internal/config"
	"github.com/felix-wang/glic-switch/internal/platform"
)

type StatusOutput struct {
	LauncherEnabled    bool   `json:"launcher_enabled"`
	MultiInstance      bool   `json:"multi_instance"`
	VariationsCountry  string `json:"variations_country"`
	SafeSeedPermanent  string `json:"safe_seed_permanent"`
	SafeSeedSession    string `json:"safe_seed_session"`
	Status             string `json:"status"`
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check current Gemini configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := platform.LocalStatePath()
		if err != nil {
			return err
		}

		cfg, err := config.Read(path)
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}

		output := StatusOutput{
			LauncherEnabled:   cfg.Glic != nil && cfg.Glic.LauncherEnabled,
			MultiInstance:     cfg.Glic != nil && cfg.Glic.MultiInstanceEnabledByTier,
			VariationsCountry: cfg.Browser.VariationsCountry,
			SafeSeedPermanent: cfg.VariationsSafeSeedPermanentConsistency,
			SafeSeedSession:   cfg.VariationsSafeSeedSessionConsistency,
		}

		if output.LauncherEnabled && output.VariationsCountry == "us" {
			output.Status = "ACTIVE"
		} else {
			output.Status = "INACTIVE"
		}

		if jsonOutput {
			data, _ := json.MarshalIndent(output, "", "  ")
			fmt.Println(string(data))
			return nil
		}

		fmt.Println("Gemini (Glic) Status:")
		printStatusField("launcher_enabled", output.LauncherEnabled, output.LauncherEnabled)
		printStatusField("multi_instance", output.MultiInstance, output.MultiInstance)
		printStatusString("variations_country", output.VariationsCountry, output.VariationsCountry == "us")
		printStatusString("safe_seed_permanent", output.SafeSeedPermanent, output.SafeSeedPermanent == "us")
		printStatusString("safe_seed_session", output.SafeSeedSession, output.SafeSeedSession == "us")

		fmt.Printf("\nStatus: %s\n", output.Status)
		return nil
	},
}

func printStatusField(name string, value bool, ok bool) {
	if ok {
		fmt.Printf("  ✅ %-25s true\n", name)
	} else {
		fmt.Printf("  ❌ %-25s false\n", name)
	}
}

func printStatusString(name, value string, ok bool) {
	if ok {
		fmt.Printf("  ✅ %-25s %s\n", name, value)
	} else {
		fmt.Printf("  ❌ %-25s %s\n", name, value)
	}
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
