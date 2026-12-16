package main

import (
	"slices"
	"testing"
)

func TestSplitLines(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"empty file", "", nil},
		{"blank line", "\n", []string{""}},
		{"CRLF and trailing whitespace", "  first  \r\nsecond\t\r\n", []string{"  first  ", "second\t"}},
		{"blank last line", "first\n\n", []string{"first", ""}},
		{"no final newline", "first\nsecond", []string{"first", "second"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := splitLines(test.text); !slices.Equal(got, test.want) {
				t.Errorf("splitLines(%q) = %q, want %q", test.text, got, test.want)
			}
		})
	}
}

func TestMatchingRanges(t *testing.T) {
	lines := []string{"prefix exact", "exact", "line", "EXACT", "line", "exact", "line"}
	want := []LineRange{{StartLine: 2, EndLine: 3}, {StartLine: 6, EndLine: 7}}
	if got := matchingRanges(lines, []string{"exact", "line"}); !slices.Equal(got, want) {
		t.Errorf("matchingRanges = %+v, want %+v", got, want)
	}
	if got := matchingRanges(lines, []string{"exact ", "line"}); len(got) != 0 {
		t.Errorf("matchingRanges found %+v for a quote with different whitespace", got)
	}
}
