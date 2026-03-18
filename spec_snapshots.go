package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func newSpecSnapshotSaver(dir, sourceFile string) (VerificationSnapshotSaver, error) {
	if dir == "" {
		return nil, nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create spec snapshot directory: %w", err)
	}

	generatedExt := filepath.Ext(sourceFile)
	generatedSuffix := ".generated"
	if generatedExt != "" {
		generatedSuffix += generatedExt
	}
	if generatedExt != ".txt" {
		generatedSuffix += ".txt"
	}

	return func(snapshot VerificationSnapshot) error {
		baseName := fmt.Sprintf("iteration-%02d-similarity-%.1f", snapshot.Iteration, snapshot.Similarity)

		specPath := filepath.Join(dir, baseName+".spec.md")
		if err := os.WriteFile(specPath, []byte(snapshot.Spec+"\n"), 0644); err != nil {
			return fmt.Errorf("write spec snapshot %s: %w", specPath, err)
		}

		generatedPath := filepath.Join(dir, baseName+generatedSuffix)
		if err := os.WriteFile(generatedPath, []byte(snapshot.GeneratedCode), 0644); err != nil {
			return fmt.Errorf("write generated code snapshot %s: %w", generatedPath, err)
		}

		diffPath := filepath.Join(dir, baseName+".diff.txt")
		if err := os.WriteFile(diffPath, []byte(snapshot.Diff), 0644); err != nil {
			return fmt.Errorf("write diff snapshot %s: %w", diffPath, err)
		}

		return nil
	}, nil
}
