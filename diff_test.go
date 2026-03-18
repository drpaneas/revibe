package main

import (
	"strings"
	"testing"
)

func TestNormalizeCodeNormalizesLineEndings(t *testing.T) {
	input := "first \t\r\nsecond\r\n\r\n"

	got := normalizeCode(input)
	want := "first\nsecond"
	if got != want {
		t.Fatalf("normalizeCode() = %q, want %q", got, want)
	}
}

func TestCompareCodeTreatsCRLFAndLFSame(t *testing.T) {
	result := compareCode("first\r\nsecond\r\n", "first\nsecond\n")
	if !result.Match {
		t.Fatalf("compareCode() reported mismatch for equivalent line endings: %#v", result)
	}
	if result.Similarity != 100.0 {
		t.Fatalf("compareCode() similarity = %.1f, want 100.0", result.Similarity)
	}
}

func TestCompareCodeProducesDiffWithoutExternalTools(t *testing.T) {
	result := compareCode("a\nb\nc\n", "a\nx\nc\n")
	if result.Match {
		t.Fatal("compareCode() unexpectedly reported a match")
	}
	if result.Diff == "" {
		t.Fatal("compareCode() returned an empty diff")
	}
	if !strings.Contains(result.Diff, "- b") {
		t.Fatalf("diff %q does not include the removed line", result.Diff)
	}
	if !strings.Contains(result.Diff, "+ x") {
		t.Fatalf("diff %q does not include the added line", result.Diff)
	}
}
