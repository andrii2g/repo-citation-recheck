package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderReportShowsEvidenceAndEscapesText(t *testing.T) {
	var out bytes.Buffer
	report := Report{
		TargetCommit: "target-commit",
		Results: []Result{
			{
				Citation: Citation{
					ID: "moved <example>", Path: "src/check&test.txt",
					StartLine: 5, EndLine: 6, Quote: "  <value>\n\t& detail",
				},
				OriginalCommit: "original-commit",
				Status:         statusMoved,
				Reason:         "Multiple matching locations",
				TargetRanges:   []LineRange{{StartLine: 9, EndLine: 10}, {StartLine: 14, EndLine: 15}},
			},
			{
				Citation: Citation{
					ID: "invalid", Path: "src/other.txt",
					StartLine: 2, EndLine: 2, Quote: "wrong value",
				},
				OriginalCommit: "original-commit",
				OriginalText:   "<actual value>",
				Status:         statusInvalidOriginal,
				Reason:         "Quote differs from cited lines",
			},
		},
	}
	if err := renderReport(&out, report); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		"target-commit", "original-commit", "Lines 5–6", "Lines 9–10", "Lines 14–15",
		`data-status="moved"`, "moved &lt;example&gt;", "src/check&amp;test.txt", "Multiple matching locations",
		"<pre><code>  &lt;value&gt;\n\t&amp; detail</code></pre>",
		`data-status="invalid_original"`, "Search skipped", "Quote differs from cited lines",
		"<pre><code>&lt;actual value&gt;</code></pre>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("report missing %q", want)
		}
	}
}
