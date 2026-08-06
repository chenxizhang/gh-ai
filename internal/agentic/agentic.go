package agentic

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const loopConfig = ".agentic-loop.yml"

const defaultLoopConfig = `version: 1
loop:
  - assess
  - plan
  - act
  - verify
  - learn
metrics:
  - test_pass_rate
  - cycle_time
  - fix_reopen_rate
`

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "eval":
		return runEval(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runInit(args []string, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("path", ".", "target repository path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	target := filepath.Join(*path, loopConfig)
	if err := ensureFile(target, defaultLoopConfig); err != nil {
		fmt.Fprintf(stderr, "init failed: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "initialized: %s\n", target)
	fmt.Fprintln(stdout, "next: run `gh ai eval --path .` to inspect readiness")
	return 0
}

func runEval(args []string, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("path", ".", "target repository path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	report, err := evaluate(*path)
	if err != nil {
		fmt.Fprintf(stderr, "eval failed: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "agentic readiness score: %d/100\n", report.score)
	for _, line := range report.details {
		fmt.Fprintf(stdout, "- %s\n", line)
	}

	if len(report.suggestions) > 0 {
		fmt.Fprintln(stdout, "suggestions:")
		for _, s := range report.suggestions {
			fmt.Fprintf(stdout, "- %s\n", s)
		}
	}

	return 0
}

type readinessReport struct {
	score       int
	details     []string
	suggestions []string
}

func evaluate(root string) (readinessReport, error) {
	info, err := os.Stat(root)
	if err != nil {
		return readinessReport{}, err
	}
	if !info.IsDir() {
		return readinessReport{}, errors.New("path is not a directory")
	}

	score := 0
	var details []string
	var suggestions []string

	if fileExists(filepath.Join(root, "go.mod")) {
		score += 20
		details = append(details, "go.mod found")
	} else {
		suggestions = append(suggestions, "add go.mod to define module and reproducible builds")
	}

	if fileExists(filepath.Join(root, "README.md")) {
		score += 20
		details = append(details, "README.md found")
	} else {
		suggestions = append(suggestions, "add README.md with workflow and contribution guide")
	}

	if fileExists(filepath.Join(root, loopConfig)) {
		score += 20
		details = append(details, loopConfig+" found")
	} else {
		suggestions = append(suggestions, "run `gh-ai init` to bootstrap "+loopConfig)
	}

	hasTests, err := hasFilesWithSuffix(root, "_test.go")
	if err != nil {
		return readinessReport{}, err
	}
	if hasTests {
		score += 20
		details = append(details, "tests found")
	} else {
		suggestions = append(suggestions, "add focused unit tests to shorten feedback loops")
	}

	hasCI, err := dirExists(filepath.Join(root, ".github", "workflows"))
	if err != nil {
		return readinessReport{}, err
	}
	if hasCI {
		score += 20
		details = append(details, "CI workflows found")
	} else {
		suggestions = append(suggestions, "add CI workflows to automate verify stage")
	}

	if len(details) == 0 {
		details = append(details, "no readiness signals found")
	}

	return readinessReport{
		score:       score,
		details:     details,
		suggestions: suggestions,
	}, nil
}

func ensureFile(path string, content string) error {
	if fileExists(path) {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func fileExists(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir()
}

func dirExists(path string) (bool, error) {
	stat, err := os.Stat(path)
	if err == nil {
		return stat.IsDir(), nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func hasFilesWithSuffix(root string, suffix string) (bool, error) {
	found := false
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, suffix) {
			found = true
			return fs.SkipAll
		}
		return nil
	})

	if errors.Is(err, fs.SkipAll) || err == nil {
		return found, nil
	}
	return false, err
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "gh ai: maximize repository agentic loop")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  gh ai init [--path <repo>]")
	fmt.Fprintln(w, "  gh ai eval [--path <repo>]")
}
