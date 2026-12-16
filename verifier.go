package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"slices"
	"strings"
	"unicode/utf8"
)

type Citation struct {
	ID        string `json:"id"`
	Commit    string `json:"commit"`
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Quote     string `json:"quote"`
}

type LineRange struct {
	StartLine int
	EndLine   int
}

type Status string

const (
	statusMatches         Status = "matches"
	statusMoved           Status = "moved"
	statusChanged         Status = "changed"
	statusInvalidOriginal Status = "invalid_original"
)

type Result struct {
	Citation       Citation
	OriginalCommit string
	OriginalText   string
	Status         Status
	Reason         string
	TargetRanges   []LineRange
}

type Report struct {
	TargetCommit string
	Results      []Result
}

type repository string

func (repo repository) git(args ...string) *exec.Cmd {
	options := []string{"--no-replace-objects", "--literal-pathspecs", "-C", string(repo)}
	return exec.Command("git", append(options, args...)...)
}

func gitError(command string, err error) error {
	var failure *exec.ExitError
	if errors.As(err, &failure) {
		if message := strings.TrimSpace(string(failure.Stderr)); message != "" {
			return fmt.Errorf("git %s: %s", command, message)
		}
	}
	return fmt.Errorf("git %s: %w", command, err)
}

// resolve returns an empty ID when Git cannot resolve the revision to a commit.
func (repo repository) resolve(revision string) (string, error) {
	output, err := repo.git("rev-parse", "--verify", "--quiet", "--end-of-options", revision+"^{commit}").Output()
	if err != nil {
		var failure *exec.ExitError
		if errors.As(err, &failure) && failure.ExitCode() == 1 {
			return "", nil
		}
		return "", gitError("rev-parse", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// readText distinguishes a missing or unsupported path from a Git failure.
func (repo repository) readText(commit, path string) (lines []string, unavailable string, err error) {
	entry, err := repo.git("ls-tree", "--full-tree", "-z", commit, "--", path).Output()
	if err != nil {
		return nil, "", gitError("ls-tree", err)
	}
	if len(entry) == 0 {
		return nil, "The file is absent at this path.", nil
	}
	metadata, name, found := strings.Cut(string(entry), "\t")
	fields := strings.Fields(metadata)
	if !found || len(fields) != 3 || name != path+"\x00" {
		return nil, "", fmt.Errorf("unexpected Git tree entry for %q", path)
	}
	if fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
		return nil, "The path does not contain a regular file.", nil
	}
	content, err := repo.git("cat-file", "blob", fields[2]).Output()
	if err != nil {
		return nil, "", gitError("cat-file", err)
	}
	text := string(content)
	if !utf8.ValidString(text) || strings.ContainsRune(text, '\x00') {
		return nil, "The file is not UTF-8 text.", nil
	}
	return splitLines(text), "", nil
}

func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func matchingRanges(lines, quote []string) []LineRange {
	var ranges []LineRange
	for offset := 0; offset <= len(lines)-len(quote); offset++ {
		if slices.Equal(lines[offset:offset+len(quote)], quote) {
			ranges = append(ranges, LineRange{StartLine: offset + 1, EndLine: offset + len(quote)})
		}
	}
	return ranges
}

func verify(repo repository, target string, citations []Citation) (Report, error) {
	commit, err := repo.resolve(target)
	if err != nil {
		return Report{}, fmt.Errorf("resolve target %q: %w", target, err)
	}
	if commit == "" {
		return Report{}, fmt.Errorf("target %q does not resolve to a commit", target)
	}
	report := Report{TargetCommit: commit}
	for _, citation := range citations {
		result, err := verifyCitation(repo, commit, citation)
		if err != nil {
			return Report{}, fmt.Errorf("citation %q: %w", citation.ID, err)
		}
		report.Results = append(report.Results, result)
	}
	return report, nil
}

func verifyCitation(repo repository, target string, citation Citation) (Result, error) {
	result := Result{Citation: citation, Status: statusInvalidOriginal}
	if citation.Commit == "" {
		result.Reason = "The original commit is required."
		return result, nil
	}
	commit, err := repo.resolve(citation.Commit)
	if err != nil {
		return Result{}, fmt.Errorf("resolve original %q: %w", citation.Commit, err)
	}
	if commit == "" {
		result.Reason = "The original revision does not resolve to a commit."
		return result, nil
	}
	result.OriginalCommit = commit
	if citation.Path == "." || !fs.ValidPath(citation.Path) || strings.ContainsAny(citation.Path, "\\\x00") {
		result.Reason = "The path must be relative to the repository root and use forward slashes."
		return result, nil
	}
	if citation.StartLine < 1 || citation.EndLine < citation.StartLine {
		result.Reason = "The original line range must be 1-based and inclusive."
		return result, nil
	}
	quote := splitLines(citation.Quote)
	if len(quote) == 0 {
		result.Reason = "The citation must contain a quote."
		return result, nil
	}
	original, unavailable, err := repo.readText(commit, citation.Path)
	if err != nil {
		return Result{}, fmt.Errorf("read original %q: %w", citation.Path, err)
	}
	if unavailable != "" {
		result.Reason = unavailable
		return result, nil
	}
	if citation.EndLine > len(original) {
		result.Reason = fmt.Sprintf("The original file has %d lines, so the cited range is out of bounds.", len(original))
		return result, nil
	}
	span := original[citation.StartLine-1 : citation.EndLine]
	if !slices.Equal(span, quote) {
		result.OriginalText = strings.Join(span, "\n")
		result.Reason = "The quote differs from the text at the cited lines."
		return result, nil
	}
	return recheckTarget(repo, target, result, quote)
}

func recheckTarget(repo repository, target string, result Result, quote []string) (Result, error) {
	lines, unavailable, err := repo.readText(target, result.Citation.Path)
	if err != nil {
		return Result{}, fmt.Errorf("read target %q: %w", result.Citation.Path, err)
	}
	result.Status = statusChanged
	result.Reason = "The original quote verifies, but the target file contains no exact match."
	if unavailable != "" {
		result.Reason = "The original quote verifies. " + unavailable
		return result, nil
	}
	start, end := result.Citation.StartLine, result.Citation.EndLine
	if end <= len(lines) && slices.Equal(lines[start-1:end], quote) {
		result.Status = statusMatches
		result.Reason = "The quote matches at the cited lines in both commits."
		result.TargetRanges = []LineRange{{StartLine: start, EndLine: end}}
		return result, nil
	}
	result.TargetRanges = matchingRanges(lines, quote)
	if len(result.TargetRanges) == 0 {
		return result, nil
	}
	result.Status = statusMoved
	result.Reason = "The exact quote appears at a different line range in the same file."
	if len(result.TargetRanges) > 1 {
		result.Reason = "The exact quote appears at multiple other line ranges in the same file."
	}
	return result, nil
}
