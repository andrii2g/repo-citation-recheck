package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("repo-citation-recheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	repo := flags.String("repo", ".", "path to the local Git repository")
	target := flags.String("target", "", "target Git commit, branch, or tag (required)")
	manifest := flags.String("citations", "", "path to the JSON citation manifest (required)")
	output := flags.String("out", "proof.html", "path for the HTML report")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *repo == "" || *target == "" || *manifest == "" || *output == "" {
		fmt.Fprintln(stderr, "Provide --target and --citations, with no positional arguments.")
		flags.Usage()
		return 2
	}
	if err := writeProof(repository(*repo), *target, *manifest, *output); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func writeProof(repo repository, target, manifest, output string) error {
	data, err := os.ReadFile(manifest)
	if err != nil {
		return fmt.Errorf("read citations: %w", err)
	}
	citations, err := decodeCitations(data)
	if err != nil {
		return fmt.Errorf("read citations %q: %w", manifest, err)
	}
	report, err := verify(repo, target, citations)
	if err != nil {
		return err
	}
	var html bytes.Buffer
	if err := renderReport(&html, report); err != nil {
		return fmt.Errorf("render report: %w", err)
	}
	if err := os.WriteFile(output, html.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func decodeCitations(data []byte) ([]Citation, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var citations []Citation
	if err := decoder.Decode(&citations); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, errors.New("expected a single JSON array")
	}
	if len(citations) == 0 {
		return nil, errors.New("the citation array is empty")
	}
	ids := make(map[string]bool, len(citations))
	for i, citation := range citations {
		if strings.TrimSpace(citation.ID) == "" {
			return nil, fmt.Errorf("citation %d has no id", i+1)
		}
		if ids[citation.ID] {
			return nil, fmt.Errorf("duplicate citation id %q", citation.ID)
		}
		ids[citation.ID] = true
	}
	return citations, nil
}
