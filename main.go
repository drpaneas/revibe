package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var newClientFn = NewClient
var analyzeFn = Analyze
var verifyFn = Verify

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("revibe", flag.ContinueOnError)
	flags.SetOutput(stderr)

	outputFile := flags.String("o", "", "write spec to file instead of stdout")
	noVerify := flags.Bool("no-verify", false, "skip verification step")
	maxIterations := flags.Int("max-iterations", 10, "maximum refinement iterations")
	consistencyPasses := flags.Int("consistency-passes", 3, "number of identical regenerations required to confirm determinism")
	saveSpecsDir := flags.String("save-specs-dir", "", "write each verification iteration's spec, generated code, and diff to this directory")
	model := flags.String("model", "", "override Claude model (default: claude-opus-4-6)")
	maxTokens := flags.Int64("max-tokens", 128000, "maximum output tokens per API call")

	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: revibe [flags] <source-file>\n\n")
		fmt.Fprintf(stderr, "Reverse vibe coding: generate a specification from source code that,\n")
		fmt.Fprintf(stderr, "when fed to an LLM, precisely reproduces the original code.\n\n")
		fmt.Fprintf(stderr, "Authentication (checked in order):\n")
		fmt.Fprintf(stderr, "  Vertex AI:  set CLAUDE_CODE_USE_VERTEX=1, CLOUD_ML_REGION, ANTHROPIC_VERTEX_PROJECT_ID\n")
		fmt.Fprintf(stderr, "  Direct API: set ANTHROPIC_API_KEY\n\n")
		fmt.Fprintf(stderr, "Flags:\n")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 1
	}

	if flags.NArg() < 1 {
		flags.Usage()
		return 1
	}

	if !*noVerify {
		if err := validateVerificationConfig(*maxIterations, *consistencyPasses); err != nil {
			fmt.Fprintf(stderr, "Invalid verification settings: %v\n", err)
			return 1
		}
	}

	sourceFile := flags.Arg(0)
	sourceCode, err := os.ReadFile(sourceFile)
	if err != nil {
		fmt.Fprintf(stderr, "Error reading %s: %v\n", sourceFile, err)
		return 1
	}

	client, err := newClientFn(*model, *maxTokens)
	if err != nil {
		fmt.Fprintf(stderr, "Error creating client: %v\n", err)
		return 1
	}

	ctx := context.Background()
	filename := filepath.Base(sourceFile)
	specSaver, err := newSpecSnapshotSaver(*saveSpecsDir, sourceFile)
	if err != nil {
		fmt.Fprintf(stderr, "Error creating spec snapshot saver: %v\n", err)
		return 1
	}

	fmt.Fprintf(stderr, "Analyzing %s (%d bytes)...\n", filename, len(sourceCode))
	spec, err := analyzeFn(ctx, client, filename, string(sourceCode))
	if err != nil {
		fmt.Fprintf(stderr, "Analysis error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stderr, "Spec generated (%d chars)\n", len(spec))

	if !*noVerify {
		fmt.Fprintf(stderr, "\nStarting verification (%d max iterations, %d consistency passes)...\n",
			*maxIterations, *consistencyPasses)
		spec, err = verifyFn(ctx, client, string(sourceCode), spec, *maxIterations, *consistencyPasses, stderr, specSaver)
		if err != nil {
			fmt.Fprintf(stderr, "Verification error: %v\n", err)
			return 1
		}
	}

	if *outputFile != "" {
		err = os.WriteFile(*outputFile, []byte(spec+"\n"), 0644)
		if err != nil {
			fmt.Fprintf(stderr, "Error writing %s: %v\n", *outputFile, err)
			return 1
		}
		fmt.Fprintf(stderr, "Spec written to %s\n", *outputFile)
	} else {
		fmt.Fprint(stdout, spec)
	}

	return 0
}
