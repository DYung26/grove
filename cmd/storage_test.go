package cmd

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestStorageThresholdsJSON(t *testing.T) {
	t.Setenv("GROVE_STORAGE_WARN_PERCENT", "70")
	t.Setenv("GROVE_STORAGE_BLOCK_PERCENT", "80")
	t.Setenv("GROVE_STORAGE_CRITICAL_PERCENT", "92")

	var out bytes.Buffer
	storageThresholdsJSON = true
	t.Cleanup(func() { storageThresholdsJSON = false })
	storageThresholdsCmd.SetOut(&out)
	if err := storageThresholdsCmd.RunE(storageThresholdsCmd, nil); err != nil {
		t.Fatalf("storage thresholds failed: %v", err)
	}
	var got struct {
		WarnPercent     int `json:"warn_percent"`
		BlockPercent    int `json:"block_percent"`
		CriticalPercent int `json:"critical_percent"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.WarnPercent != 70 || got.BlockPercent != 80 || got.CriticalPercent != 92 {
		t.Fatalf("unexpected thresholds: %+v", got)
	}
}
