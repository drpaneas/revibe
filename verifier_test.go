package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func TestVerifyRejectsInvalidConfiguration(t *testing.T) {
	t.Run("max iterations", func(t *testing.T) {
		_, err := Verify(context.Background(), nil, "original", "spec", 0, 1, io.Discard, nil)
		if err == nil {
			t.Fatal("Verify() returned nil error for max-iterations=0")
		}
		if !strings.Contains(err.Error(), "max-iterations") {
			t.Fatalf("Verify() error = %q, want mention of max-iterations", err)
		}
	})

	t.Run("consistency passes", func(t *testing.T) {
		_, err := Verify(context.Background(), nil, "original", "spec", 1, 0, io.Discard, nil)
		if err == nil {
			t.Fatal("Verify() returned nil error for consistency-passes=0")
		}
		if !strings.Contains(err.Error(), "consistency-passes") {
			t.Fatalf("Verify() error = %q, want mention of consistency-passes", err)
		}
	})
}

func TestVerifyReturnsErrorWhenIterationsAreExhausted(t *testing.T) {
	originalRegenerateFn := regenerateFn
	originalRefineFn := refineFn
	t.Cleanup(func() {
		regenerateFn = originalRegenerateFn
		refineFn = originalRefineFn
	})

	regenerateCalls := 0
	regenerateFn = func(ctx context.Context, client *Client, spec string) (string, error) {
		regenerateCalls++
		return "package main\n", nil
	}

	refineCalls := 0
	refineFn = func(ctx context.Context, client *Client, spec, originalCode, generatedCode, diff string) (string, error) {
		refineCalls++
		if diff == "" {
			t.Fatal("Refine() received an empty diff")
		}
		return spec + "\nrefined", nil
	}

	spec, err := Verify(context.Background(), nil, "package main\nfunc main() {}\n", "initial spec", 1, 1, io.Discard, nil)
	if err == nil {
		t.Fatal("Verify() returned nil error after exhausting iterations")
	}
	if !strings.Contains(err.Error(), "did not achieve a consistent exact match") {
		t.Fatalf("Verify() error = %q, want exhaustion error", err)
	}
	if spec != "initial spec\nrefined" {
		t.Fatalf("Verify() returned spec %q, want refined spec", spec)
	}
	if regenerateCalls != 1 {
		t.Fatalf("regenerateFn calls = %d, want 1", regenerateCalls)
	}
	if refineCalls != 1 {
		t.Fatalf("refineFn calls = %d, want 1", refineCalls)
	}
}

func TestVerifySucceedsAfterExactMatchAndConsistencyPasses(t *testing.T) {
	originalRegenerateFn := regenerateFn
	originalRefineFn := refineFn
	t.Cleanup(func() {
		regenerateFn = originalRegenerateFn
		refineFn = originalRefineFn
	})

	regenerateCalls := 0
	regenerateFn = func(ctx context.Context, client *Client, spec string) (string, error) {
		regenerateCalls++
		return "package main\nfunc main() {}\n", nil
	}

	refineFn = func(ctx context.Context, client *Client, spec, originalCode, generatedCode, diff string) (string, error) {
		t.Fatal("Refine() should not be called for exact matches")
		return "", nil
	}

	spec, err := Verify(context.Background(), nil, "package main\nfunc main() {}\n", "stable spec", 2, 2, io.Discard, nil)
	if err != nil {
		t.Fatalf("Verify() returned unexpected error: %v", err)
	}
	if spec != "stable spec" {
		t.Fatalf("Verify() returned spec %q, want original spec", spec)
	}
	if regenerateCalls != 3 {
		t.Fatalf("regenerateFn calls = %d, want 3", regenerateCalls)
	}
}

func TestVerifyWritesDiagnosticsToProvidedWriter(t *testing.T) {
	originalRegenerateFn := regenerateFn
	originalRefineFn := refineFn
	t.Cleanup(func() {
		regenerateFn = originalRegenerateFn
		refineFn = originalRefineFn
	})

	regenerateFn = func(ctx context.Context, client *Client, spec string) (string, error) {
		return "package main\nfunc main() {}\n", nil
	}
	refineFn = func(ctx context.Context, client *Client, spec, originalCode, generatedCode, diff string) (string, error) {
		t.Fatal("Refine() should not be called for exact matches")
		return "", nil
	}

	var diagnostics bytes.Buffer
	_, err := Verify(context.Background(), nil, "package main\nfunc main() {}\n", "stable spec", 1, 1, &diagnostics, nil)
	if err != nil {
		t.Fatalf("Verify() returned unexpected error: %v", err)
	}

	output := diagnostics.String()
	if !strings.Contains(output, "--- Iteration 1/1 ---") {
		t.Fatalf("Verify() output %q does not contain iteration log", output)
	}
	if !strings.Contains(output, "Exact match! Running 1 consistency passes...") {
		t.Fatalf("Verify() output %q does not contain consistency log", output)
	}
	if !strings.Contains(output, "All 1 consistency passes passed. Spec is deterministic.") {
		t.Fatalf("Verify() output %q does not contain success log", output)
	}
}

func TestDescribeBlankLineMismatchDetectsFormattingOnlyDifferences(t *testing.T) {
	original := "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n\n}\n"
	generated := "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n"

	got := describeBlankLineMismatch(original, generated)
	if got == "" {
		t.Fatal("describeBlankLineMismatch() returned empty guidance")
	}
	if !strings.Contains(got, "Formatting-only mismatch detected") {
		t.Fatalf("guidance %q does not mention formatting-only mismatch", got)
	}
	if !strings.Contains(got, "fmt.Println(\"hello\")") {
		t.Fatalf("guidance %q does not include the mismatched context line", got)
	}
	if !strings.Contains(got, "original code has 1 blank line(s) and the generated code has 0") {
		t.Fatalf("guidance %q does not include the exact blank-line counts", got)
	}
}

func TestDescribeBlankLineMismatchIgnoresSemanticDifferences(t *testing.T) {
	original := "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n"
	generated := "package main\n\nfunc main() {\n\tfmt.Println(\"bye\")\n}\n"

	got := describeBlankLineMismatch(original, generated)
	if got != "" {
		t.Fatalf("describeBlankLineMismatch() = %q, want empty guidance", got)
	}
}

func TestBuildRefineUserMessageIncludesFormattingGuidance(t *testing.T) {
	original := "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n\n}\n"
	generated := "package main\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n"

	message := buildRefineUserMessage("spec text", original, generated, "-\n")
	if !strings.Contains(message, "<formatting-guidance>") {
		t.Fatalf("buildRefineUserMessage() output %q does not include formatting guidance", message)
	}
	if !strings.Contains(message, "Fix only blank-line placement.") {
		t.Fatalf("buildRefineUserMessage() output %q does not include blank-line instruction", message)
	}
}

func TestVerifySavesSpecSnapshotForEachIteration(t *testing.T) {
	originalRegenerateFn := regenerateFn
	originalRefineFn := refineFn
	t.Cleanup(func() {
		regenerateFn = originalRegenerateFn
		refineFn = originalRefineFn
	})

	regenerateCalls := 0
	regenerateFn = func(ctx context.Context, client *Client, spec string) (string, error) {
		regenerateCalls++
		if regenerateCalls == 1 {
			return "package main\n", nil
		}
		return "package main\nfunc main() {}\n", nil
	}

	refineFn = func(ctx context.Context, client *Client, spec, originalCode, generatedCode, diff string) (string, error) {
		return spec + "\nrefined", nil
	}

	var snapshots []VerificationSnapshot
	saveSnapshot := func(snapshot VerificationSnapshot) error {
		snapshots = append(snapshots, snapshot)
		return nil
	}

	_, err := Verify(context.Background(), nil, "package main\nfunc main() {}\n", "initial spec", 2, 1, io.Discard, saveSnapshot)
	if err != nil {
		t.Fatalf("Verify() returned unexpected error: %v", err)
	}

	if len(snapshots) != 2 {
		t.Fatalf("saved %d snapshots, want 2", len(snapshots))
	}
	if snapshots[0].Iteration != 1 || snapshots[0].Spec != "initial spec" {
		t.Fatalf("first snapshot = %#v, want iteration 1 for initial spec", snapshots[0])
	}
	if snapshots[0].Similarity >= 100.0 {
		t.Fatalf("first snapshot similarity = %.1f, want mismatch", snapshots[0].Similarity)
	}
	if snapshots[0].GeneratedCode != "package main\n" {
		t.Fatalf("first snapshot generated code = %q, want %q", snapshots[0].GeneratedCode, "package main\n")
	}
	if snapshots[0].Diff == "" {
		t.Fatal("first snapshot diff should not be empty")
	}
	if snapshots[1].Iteration != 2 || snapshots[1].Spec != "initial spec\nrefined" {
		t.Fatalf("second snapshot = %#v, want iteration 2 for refined spec", snapshots[1])
	}
	if snapshots[1].Similarity != 100.0 {
		t.Fatalf("second snapshot similarity = %.1f, want 100.0", snapshots[1].Similarity)
	}
	if snapshots[1].GeneratedCode != "package main\nfunc main() {}\n" {
		t.Fatalf("second snapshot generated code = %q, want %q", snapshots[1].GeneratedCode, "package main\nfunc main() {}\n")
	}
	if snapshots[1].Diff != "" {
		t.Fatalf("second snapshot diff = %q, want empty diff for exact match", snapshots[1].Diff)
	}
}
