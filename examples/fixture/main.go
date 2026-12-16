// Command fixture creates the two Git revisions used by the demo.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed testdata/original.txt
var originalSnapshot string

//go:embed testdata/target.txt
var targetSnapshot string

const fixturePath = "policy.txt"

type citation struct {
	ID        string `json:"id"`
	Commit    string `json:"commit"`
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Quote     string `json:"quote"`
}

func main() {
	out := flag.String("out", "", "new directory for the fixture repository and citations")
	flag.Parse()
	if *out == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := generate(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(out string) (err error) {
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	if err := os.Mkdir(out, 0o755); err != nil {
		return fmt.Errorf("create fixture directory: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(out))
		}
	}()

	repo := filepath.Join(out, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		return err
	}
	if _, err := runGit(repo, "init", "--initial-branch=main", "--object-format=sha1", "--template="); err != nil {
		return err
	}
	if err := commitSnapshot(repo, originalSnapshot, "Record original policy"); err != nil {
		return err
	}
	original, err := runGit(repo, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if err := commitSnapshot(repo, targetSnapshot, "Reorganize and update policy"); err != nil {
		return err
	}

	citations := []citation{
		{"still-matches", original, fixturePath, 2, 2, "mode=enabled"},
		{"moved", original, fixturePath, 5, 6, "retry.initial_ms=100\nretry.max_attempts=3"},
		{"changed", original, fixturePath, 12, 12, "retention.days=30"},
		{"invalid-original", original, fixturePath, 15, 15, "audit.enabled=true"},
	}
	data, err := json.MarshalIndent(citations, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "citations.json"), append(data, '\n'), 0o644)
}

func commitSnapshot(repo, content, message string) error {
	// A Go source checkout can use CRLF even when the fixture must use LF.
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if err := os.WriteFile(filepath.Join(repo, fixturePath), []byte(content), 0o644); err != nil {
		return err
	}
	if _, err := runGit(repo, "add", "--", fixturePath); err != nil {
		return err
	}
	_, err := runGit(repo, "commit", "-m", message)
	return err
}

func runGit(repo string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = repo
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(variable), "GIT_") {
			command.Env = append(command.Env, variable)
		}
	}
	command.Env = append(command.Env,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Fixture",
		"GIT_AUTHOR_EMAIL=fixture@example.invalid",
		"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=Fixture",
		"GIT_COMMITTER_EMAIL=fixture@example.invalid",
		"GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
	)
	output, err := command.Output()
	if exitErr, ok := err.(*exec.ExitError); ok {
		return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, strings.TrimSpace(string(exitErr.Stderr)))
	}
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(output)), nil
}
