package agentic

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInitCreatesLoopConfig(t *testing.T) {
	repo := t.TempDir()
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"init", "--path", repo}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d, stderr=%q", code, errOut.String())
	}

	target := filepath.Join(repo, loopConfig)
	if !fileExists(target) {
		t.Fatalf("expected %s to exist", target)
	}
	if !strings.Contains(out.String(), "next: run `gh ai eval --path .`") {
		t.Fatalf("unexpected init output: %q", out.String())
	}
}

func TestRunEvalReportsScoreAndSuggestions(t *testing.T) {
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Run([]string{"eval", "--path", repo}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d, stderr=%q", code, errOut.String())
	}

	output := out.String()
	if !strings.Contains(output, "agentic readiness score: 20/100") {
		t.Fatalf("unexpected score output: %q", output)
	}
	if !strings.Contains(output, "suggestions:") {
		t.Fatalf("expected suggestions in output: %q", output)
	}
}

func TestRunEvalUsesExtensionCommandInSuggestions(t *testing.T) {
	var out, errOut bytes.Buffer

	code := Run([]string{"eval", "--path", t.TempDir()}, &out, &errOut)
	if code != 0 {
		t.Fatalf("Run returned %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "run `gh ai init`") {
		t.Fatalf("unexpected eval output: %q", out.String())
	}
}
