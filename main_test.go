package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHelpReturnsZero(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"-h"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0", exitCode)
	}
	if stdout.Len() != 0 {
		t.Fatalf("run() wrote unexpected stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Usage: revibe [flags] <source-file>") {
		t.Fatalf("help output %q does not contain usage", stderr.String())
	}
}

func TestRunRequiresSourceFile(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run(nil, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("run() exit code = %d, want 1", exitCode)
	}
	if stdout.Len() != 0 {
		t.Fatalf("run() wrote unexpected stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Usage: revibe [flags] <source-file>") {
		t.Fatalf("stderr %q does not contain usage", stderr.String())
	}
}

func TestRunRejectsInvalidVerificationSettings(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"-max-iterations", "0", "input.go"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("run() exit code = %d, want 1", exitCode)
	}
	if stdout.Len() != 0 {
		t.Fatalf("run() wrote unexpected stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Invalid verification settings: max-iterations must be at least 1") {
		t.Fatalf("stderr %q does not contain validation error", stderr.String())
	}
}

func TestRunReturnsReadErrorForMissingSourceFile(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"missing.go"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("run() exit code = %d, want 1", exitCode)
	}
	if stdout.Len() != 0 {
		t.Fatalf("run() wrote unexpected stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Error reading missing.go:") {
		t.Fatalf("stderr %q does not contain read error", stderr.String())
	}
}

func TestRunSavesVerificationSpecsToDirectory(t *testing.T) {
	originalNewClientFn := newClientFn
	originalAnalyzeFn := analyzeFn
	originalVerifyFn := verifyFn
	t.Cleanup(func() {
		newClientFn = originalNewClientFn
		analyzeFn = originalAnalyzeFn
		verifyFn = originalVerifyFn
	})

	newClientFn = func(model string, maxTokens int64) (*Client, error) {
		return &Client{}, nil
	}
	analyzeFn = func(ctx context.Context, client *Client, filename, sourceCode string) (string, error) {
		return "initial spec", nil
	}
	verifyFn = func(ctx context.Context, client *Client, originalCode, spec string, maxIterations, consistencyPasses int, stderr io.Writer, saveSnapshot VerificationSnapshotSaver) (string, error) {
		if saveSnapshot == nil {
			t.Fatal("run() did not pass a spec saver to Verify")
		}
		if err := saveSnapshot(VerificationSnapshot{
			Iteration:     1,
			Similarity:    67.0,
			Spec:          "spec at 67.0",
			GeneratedCode: "generated code at 67.0\n",
			Diff:          "- old\n+ new\n",
		}); err != nil {
			return "", err
		}
		if err := saveSnapshot(VerificationSnapshot{
			Iteration:     2,
			Similarity:    98.8,
			Spec:          "spec at 98.8",
			GeneratedCode: "generated code at 98.8\n",
			Diff:          "- old again\n+ new again\n",
		}); err != nil {
			return "", err
		}
		return "final spec", nil
	}

	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "input.go")
	if err := os.WriteFile(sourceFile, []byte("package main\n"), 0644); err != nil {
		t.Fatalf("WriteFile() failed: %v", err)
	}

	outputFile := filepath.Join(tmpDir, "final.spec.md")
	saveDir := filepath.Join(tmpDir, "saved-specs")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := run([]string{"-o", outputFile, "-save-specs-dir", saveDir, sourceFile}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr=%q", exitCode, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("run() wrote unexpected stdout: %q", stdout.String())
	}

	finalSpec, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", outputFile, err)
	}
	if string(finalSpec) != "final spec\n" {
		t.Fatalf("final spec = %q, want %q", string(finalSpec), "final spec\n")
	}

	spec67Path := filepath.Join(saveDir, "iteration-01-similarity-67.0.spec.md")
	spec67, err := os.ReadFile(spec67Path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", spec67Path, err)
	}
	if string(spec67) != "spec at 67.0\n" {
		t.Fatalf("67.0 spec = %q, want %q", string(spec67), "spec at 67.0\n")
	}
	generated67Path := filepath.Join(saveDir, "iteration-01-similarity-67.0.generated.go.txt")
	generated67, err := os.ReadFile(generated67Path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", generated67Path, err)
	}
	if string(generated67) != "generated code at 67.0\n" {
		t.Fatalf("67.0 generated code = %q, want %q", string(generated67), "generated code at 67.0\n")
	}
	diff67Path := filepath.Join(saveDir, "iteration-01-similarity-67.0.diff.txt")
	diff67, err := os.ReadFile(diff67Path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", diff67Path, err)
	}
	if string(diff67) != "- old\n+ new\n" {
		t.Fatalf("67.0 diff = %q, want %q", string(diff67), "- old\n+ new\n")
	}

	spec988Path := filepath.Join(saveDir, "iteration-02-similarity-98.8.spec.md")
	spec988, err := os.ReadFile(spec988Path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", spec988Path, err)
	}
	if string(spec988) != "spec at 98.8\n" {
		t.Fatalf("98.8 spec = %q, want %q", string(spec988), "spec at 98.8\n")
	}
	generated988Path := filepath.Join(saveDir, "iteration-02-similarity-98.8.generated.go.txt")
	generated988, err := os.ReadFile(generated988Path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", generated988Path, err)
	}
	if string(generated988) != "generated code at 98.8\n" {
		t.Fatalf("98.8 generated code = %q, want %q", string(generated988), "generated code at 98.8\n")
	}
	diff988Path := filepath.Join(saveDir, "iteration-02-similarity-98.8.diff.txt")
	diff988, err := os.ReadFile(diff988Path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", diff988Path, err)
	}
	if string(diff988) != "- old again\n+ new again\n" {
		t.Fatalf("98.8 diff = %q, want %q", string(diff988), "- old again\n+ new again\n")
	}
}
