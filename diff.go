package main

import (
	"fmt"
	"strings"
)

type DiffResult struct {
	Match      bool
	Similarity float64
	Diff       string
}

func normalizeCode(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")

	lines := strings.Split(s, "\n")
	normalized := make([]string, 0, len(lines))
	for _, line := range lines {
		normalized = append(normalized, strings.TrimRight(line, " \t"))
	}
	for len(normalized) > 0 && normalized[len(normalized)-1] == "" {
		normalized = normalized[:len(normalized)-1]
	}
	return strings.Join(normalized, "\n")
}

func compareCode(original, generated string) DiffResult {
	normOrig := normalizeCode(original)
	normGen := normalizeCode(generated)

	if normOrig == normGen {
		return DiffResult{Match: true, Similarity: 100.0}
	}

	origLines := strings.Split(normOrig, "\n")
	genLines := strings.Split(normGen, "\n")

	matching := 0
	minLen := len(origLines)
	if len(genLines) < minLen {
		minLen = len(genLines)
	}
	for i := 0; i < minLen; i++ {
		if origLines[i] == genLines[i] {
			matching++
		}
	}

	maxLen := len(origLines)
	if len(genLines) > maxLen {
		maxLen = len(genLines)
	}
	similarity := 0.0
	if maxLen > 0 {
		similarity = float64(matching) / float64(maxLen) * 100.0
	}

	diffText := unifiedDiff(normOrig, normGen)

	return DiffResult{
		Match:      false,
		Similarity: similarity,
		Diff:       diffText,
	}
}

func unifiedDiff(a, b string) string {
	aLines := strings.Split(a, "\n")
	bLines := strings.Split(b, "\n")

	var diff strings.Builder
	i, j := 0, 0
	for i < len(aLines) || j < len(bLines) {
		if i < len(aLines) && j < len(bLines) {
			if aLines[i] == bLines[j] {
				fmt.Fprintf(&diff, "  %s\n", aLines[i])
				i++
				j++
			} else if i+1 < len(aLines) && aLines[i+1] == bLines[j] {
				fmt.Fprintf(&diff, "- %s\n", aLines[i])
				i++
			} else if j+1 < len(bLines) && aLines[i] == bLines[j+1] {
				fmt.Fprintf(&diff, "+ %s\n", bLines[j])
				j++
			} else {
				fmt.Fprintf(&diff, "- %s\n", aLines[i])
				fmt.Fprintf(&diff, "+ %s\n", bLines[j])
				i++
				j++
			}
		} else if i < len(aLines) {
			fmt.Fprintf(&diff, "- %s\n", aLines[i])
			i++
		} else {
			fmt.Fprintf(&diff, "+ %s\n", bLines[j])
			j++
		}
	}
	return diff.String()
}
