package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewSpecSnapshotSaverWritesNamedFiles(t *testing.T) {
	dir := t.TempDir()

	saveSpec, err := newSpecSnapshotSaver(dir, "input.go")
	if err != nil {
		t.Fatalf("newSpecSnapshotSaver() error = %v", err)
	}
	if saveSpec == nil {
		t.Fatal("newSpecSnapshotSaver() returned nil saver")
	}

	if err := saveSpec(VerificationSnapshot{
		Iteration:     1,
		Similarity:    67.0,
		Spec:          "spec one",
		GeneratedCode: "generated one\n",
		Diff:          "- old\n+ new\n",
	}); err != nil {
		t.Fatalf("saveSpec() error = %v", err)
	}
	if err := saveSpec(VerificationSnapshot{
		Iteration:     2,
		Similarity:    98.8,
		Spec:          "spec two",
		GeneratedCode: "generated two\n",
		Diff:          "",
	}); err != nil {
		t.Fatalf("saveSpec() error = %v", err)
	}

	first, err := os.ReadFile(filepath.Join(dir, "iteration-01-similarity-67.0.spec.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(first) != "spec one\n" {
		t.Fatalf("first snapshot = %q, want %q", string(first), "spec one\n")
	}
	firstGenerated, err := os.ReadFile(filepath.Join(dir, "iteration-01-similarity-67.0.generated.go.txt"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(firstGenerated) != "generated one\n" {
		t.Fatalf("first generated snapshot = %q, want %q", string(firstGenerated), "generated one\n")
	}
	firstDiff, err := os.ReadFile(filepath.Join(dir, "iteration-01-similarity-67.0.diff.txt"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(firstDiff) != "- old\n+ new\n" {
		t.Fatalf("first diff snapshot = %q, want %q", string(firstDiff), "- old\n+ new\n")
	}

	second, err := os.ReadFile(filepath.Join(dir, "iteration-02-similarity-98.8.spec.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(second) != "spec two\n" {
		t.Fatalf("second snapshot = %q, want %q", string(second), "spec two\n")
	}
	secondGenerated, err := os.ReadFile(filepath.Join(dir, "iteration-02-similarity-98.8.generated.go.txt"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(secondGenerated) != "generated two\n" {
		t.Fatalf("second generated snapshot = %q, want %q", string(secondGenerated), "generated two\n")
	}
	secondDiff, err := os.ReadFile(filepath.Join(dir, "iteration-02-similarity-98.8.diff.txt"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(secondDiff) != "" {
		t.Fatalf("second diff snapshot = %q, want empty diff", string(secondDiff))
	}
}
