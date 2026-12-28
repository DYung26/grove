package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/dyung/grove/internal/storage"

	"github.com/spf13/cobra"
)

var storageThresholdsJSON bool

var storageCmd = &cobra.Command{
	Use:   "storage",
	Short: "Inspect Grove storage protection settings",
}

var storageThresholdsCmd = &cobra.Command{
	Use:   "thresholds",
	Short: "Print Grove's effective storage warning, block, and critical thresholds",
	RunE: func(cmd *cobra.Command, args []string) error {
		warn, block, critical, err := storage.Thresholds()
		if err != nil {
			return err
		}
		if storageThresholdsJSON {
			payload := struct {
				WarnPercent     int `json:"warn_percent"`
				BlockPercent    int `json:"block_percent"`
				CriticalPercent int `json:"critical_percent"`
			}{
				WarnPercent:     warn,
				BlockPercent:    block,
				CriticalPercent: critical,
			}
			encoded, err := json.Marshal(payload)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
			return nil
		}
		fmt.Fprintf(cmd.OutOrStdout(), "warn=%d%% block=%d%% critical=%d%%\n", warn, block, critical)
		return nil
	},
}

func init() {
	storageThresholdsCmd.Flags().BoolVar(&storageThresholdsJSON, "json", false, "Emit thresholds as JSON")
	storageCmd.AddCommand(storageThresholdsCmd)
	rootCmd.AddCommand(storageCmd)
}
