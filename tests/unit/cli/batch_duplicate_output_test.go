package cli_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/iflytek/agentbridge/cmd"
)

func TestBatchRejectsDuplicateOutputNames(t *testing.T) {
	workflow, err := os.ReadFile("../../fixtures/iflytek/iflytek_basic_start_end.yml")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		secondName    string
		overwriteFlag string
		wantCollision bool
	}{
		{"same name", "workflow.yml", "--overwrite=false", true},
		{"same name with overwrite", "workflow.yml", "--overwrite=true", true},
		{"different case", "Workflow.yml", "--overwrite=false", runtime.GOOS == "windows"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputDir, outputDir := t.TempDir(), t.TempDir()
			for _, path := range []string{filepath.Join("north", "workflow.yml"), filepath.Join("south", tt.secondName)} {
				path = filepath.Join(inputDir, path)
				if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, workflow, 0600); err != nil {
					t.Fatal(err)
				}
			}

			batch := cmd.NewBatchCmd()
			batch.SetArgs([]string{
				"--from", "iflytek", "--to", "dify",
				"--input-dir", inputDir, "--output-dir", outputDir,
				"--pattern", "*/*.yml", "--workers", "1", tt.overwriteFlag,
			})
			err := batch.Execute()
			if !tt.wantCollision {
				if err != nil {
					t.Fatal(err)
				}
				outputs, err := os.ReadDir(outputDir)
				if err != nil {
					t.Fatal(err)
				}
				if len(outputs) != 2 {
					t.Fatalf("got %d outputs, want 2", len(outputs))
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "both produce the output") {
				t.Errorf("batch.Execute() = %v, want an output collision error", err)
			}
			if _, err := os.Stat(filepath.Join(outputDir, "workflow.yml")); !os.IsNotExist(err) {
				t.Errorf("output must not be written, stat error = %v", err)
			}
		})
	}
}
