package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/iflytek/agentbridge/cmd"
	"gopkg.in/yaml.v3"
)

func TestBatchSkipsExistingOutput(t *testing.T) {
	inputDir, outputDir := t.TempDir(), t.TempDir()
	fixture, err := os.ReadFile("../../fixtures/iflytek/iflytek_basic_start_end.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"north/existing.yml", "south/existing.yml", "north/new.yml"} {
		path := filepath.Join(inputDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, fixture, 0600); err != nil {
			t.Fatal(err)
		}
	}
	existingPath := filepath.Join(outputDir, "existing.yml")
	const existingContent = "existing output must stay intact\n"
	if err := os.WriteFile(existingPath, []byte(existingContent), 0600); err != nil {
		t.Fatal(err)
	}

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if _, err := writer.WriteString("2\n"); err != nil {
		t.Fatal(err)
	}
	originalStdin := os.Stdin
	os.Stdin = reader
	defer func() { os.Stdin = originalStdin }()

	batch := cmd.NewBatchCmd()
	batch.SetArgs([]string{
		"--from", "iflytek", "--to", "dify",
		"--input-dir", inputDir, "--output-dir", outputDir, "--workers", "1",
		"--pattern", "*/*.yml",
	})
	if err := batch.Execute(); err != nil {
		t.Fatal(err)
	}

	existing, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(existing) != existingContent {
		t.Fatalf("existing output was overwritten: %q", existing)
	}
	converted, err := os.ReadFile(filepath.Join(outputDir, "new.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var result struct{ Kind string }
	if err := yaml.Unmarshal(converted, &result); err != nil {
		t.Fatal(err)
	}
	if result.Kind != "app" {
		t.Fatalf("converted output kind = %q, want app", result.Kind)
	}
}
