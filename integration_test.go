package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFixtureProof(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fixture")
	command := exec.Command("go", "run", "./examples/fixture", "-out", dir)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("create fixture: %v\n%s", err, output)
	}
	repo := repository(filepath.Join(dir, "repo"))
	count, err := repo.git("rev-list", "--count", "HEAD").Output()
	if err != nil || strings.TrimSpace(string(count)) != "2" {
		t.Fatalf("fixture commit count = %q, error = %v", count, err)
	}
	// All results must come from Git objects, even when the file on disk differs.
	if err := os.WriteFile(filepath.Join(string(repo), "policy.txt"), []byte("dirty worktree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	proof := filepath.Join(dir, "proof.html")
	var stderr bytes.Buffer
	args := []string{"--repo", string(repo), "--target", "HEAD", "--citations", filepath.Join(dir, "citations.json"), "--out", proof}
	if code := run(args, &stderr); code != 0 {
		t.Fatalf("recheck exit %d: %s", code, &stderr)
	}
	data, err := os.ReadFile(proof)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if count := strings.Count(html, `<article class="citation"`); count != 4 {
		t.Fatalf("proof has %d citation rows, want 4", count)
	}
	for _, test := range []struct {
		status Status
		want   []string
	}{
		{statusMatches, []string{"<h2>still-matches</h2>", "<li>Line 2</li>"}},
		{statusMoved, []string{"<h2>moved</h2>", "Lines 5–6", "<li>Lines 9–10</li>"}},
		{statusChanged, []string{"<h2>changed</h2>", "No exact match", "retention.days=30"}},
		{statusInvalidOriginal, []string{"<h2>invalid-original</h2>", "Search skipped", "audit.enabled=false"}},
	} {
		t.Run(string(test.status), func(t *testing.T) {
			_, section, found := strings.Cut(html, `data-status="`+string(test.status)+`">`)
			if !found {
				t.Fatal("status is missing from the proof")
			}
			section, _, _ = strings.Cut(section, "</article>")
			for _, want := range test.want {
				if !strings.Contains(section, want) {
					t.Errorf("citation row missing %q", want)
				}
			}
		})
	}

	checkedIn, err := os.ReadFile("examples/proof.html")
	if err != nil {
		t.Fatal(err)
	}
	if html != strings.ReplaceAll(string(checkedIn), "\r\n", "\n") {
		t.Error("examples/proof.html differs from the generated fixture proof")
	}
}
