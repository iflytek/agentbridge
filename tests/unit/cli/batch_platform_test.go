package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iflytek/agentbridge/cmd"
)

func TestBatchRejectsInvalidPlatformsBeforeCreatingOutput(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want string
	}{
		{"unknown source", "unknown", "dify", "unsupported source platform"},
		{"unknown target", "iflytek", "unknown", "unsupported target platform"},
		{"same platform", "iflytek", "iflytek", "source and target platforms are the same"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputDir := t.TempDir()
			outputDir := filepath.Join(t.TempDir(), "converted")
			batch := cmd.NewBatchCmd()
			batch.SetArgs([]string{
				"--from", tt.from, "--to", tt.to,
				"--input-dir", inputDir, "--output-dir", outputDir,
			})
			if err := batch.Execute(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("batch.Execute() = %v, want %q", err, tt.want)
			}
			if _, err := os.Stat(outputDir); !os.IsNotExist(err) {
				t.Errorf("output directory must not be created, stat error = %v", err)
			}
		})
	}
}
