package main

import (
	"context"
	"fmt"
	"io"
	"strings"
)

const regenerateSystemPrompt = `You are a code generator. Given a specification document, produce EXACTLY the source code it describes. Your output must be the complete, valid source file and absolutely nothing else.

Rules:
- Output ONLY source code - no explanations, no markdown fences, no preamble, no commentary
- Every character of your output will be saved directly as the source file
- Follow the specification precisely: exact names, types, signatures, string literals, formatting
- Match exact whitespace patterns, blank lines, and comment placement described in the spec
- Include a trailing newline at end of file only if the spec says to
- Do NOT add anything the spec does not describe
- Do NOT omit anything the spec describes`

const refineSystemPrompt = `You are refining a code specification to make it more deterministic. The current specification was used to generate code, but the output differs from the original source code.

Your task: analyze the diff and produce an UPDATED specification that eliminates ALL differences. Add more precise, unambiguous instructions for every area where the generated code diverged.

Rules:
- Output ONLY the complete updated specification in markdown
- Do NOT wrap it in code fences
- The updated spec must be fully self-contained (not a patch - a complete replacement)
- For each difference in the diff, add explicit instructions that remove any ambiguity
- If a string literal was wrong, quote the exact correct text
- If formatting was wrong, specify the exact formatting rule
- If ordering was wrong, specify the exact order
- Be surgical: preserve parts of the spec that already work, fix only what caused divergence`

var regenerateFn = Regenerate
var refineFn = Refine

type VerificationSnapshot struct {
	Iteration     int
	Similarity    float64
	Spec          string
	GeneratedCode string
	Diff          string
}

type VerificationSnapshotSaver func(snapshot VerificationSnapshot) error

type blankLineGap struct {
	Before string
	After  string
	Count  int
}

type blankLineLayout struct {
	NonBlankLines []string
	Gaps          []blankLineGap
}

func Regenerate(ctx context.Context, client *Client, spec string) (string, error) {
	raw, err := client.Send(ctx, regenerateSystemPrompt, spec)
	if err != nil {
		return "", fmt.Errorf("regeneration failed: %w", err)
	}
	return extractCode(raw), nil
}

func buildRefineUserMessage(spec, originalCode, generatedCode, diff string) string {
	formattingGuidance := describeBlankLineMismatch(originalCode, generatedCode)
	if formattingGuidance != "" {
		formattingGuidance = fmt.Sprintf(`
Here is additional mechanically-derived formatting guidance:

<formatting-guidance>
%s
</formatting-guidance>
`, formattingGuidance)
	}

	return fmt.Sprintf(`Here is the current specification:

<spec>
%s
</spec>

Here is the ORIGINAL source code (the ground truth):

<original>
%s
</original>

Here is the code that was GENERATED from the spec (incorrect):

<generated>
%s
</generated>

Here is the diff (lines with - are from original, + are from generated):

<diff>
%s
</diff>%s
Produce the updated specification that will eliminate all differences.`, spec, originalCode, generatedCode, diff, formattingGuidance)
}

func Refine(ctx context.Context, client *Client, spec, originalCode, generatedCode, diff string) (string, error) {
	userMessage := buildRefineUserMessage(spec, originalCode, generatedCode, diff)

	refined, err := client.Send(ctx, refineSystemPrompt, userMessage)
	if err != nil {
		return "", fmt.Errorf("refinement failed: %w", err)
	}
	return refined, nil
}

func describeBlankLineMismatch(originalCode, generatedCode string) string {
	originalLayout := buildBlankLineLayout(originalCode)
	generatedLayout := buildBlankLineLayout(generatedCode)

	if len(originalLayout.NonBlankLines) != len(generatedLayout.NonBlankLines) {
		return ""
	}
	for i := range originalLayout.NonBlankLines {
		if originalLayout.NonBlankLines[i] != generatedLayout.NonBlankLines[i] {
			return ""
		}
	}

	var mismatches []string
	for i := range originalLayout.Gaps {
		if originalLayout.Gaps[i].Count == generatedLayout.Gaps[i].Count {
			continue
		}
		mismatches = append(mismatches, fmt.Sprintf(
			"- Between `%s` and `%s`, the original code has %d blank line(s) and the generated code has %d. Reproduce the original blank-line count exactly.",
			summarizeCodeLine(originalLayout.Gaps[i].Before),
			summarizeCodeLine(originalLayout.Gaps[i].After),
			originalLayout.Gaps[i].Count,
			generatedLayout.Gaps[i].Count,
		))
	}

	if len(mismatches) == 0 {
		return ""
	}

	return strings.Join(append([]string{
		"Formatting-only mismatch detected: after removing blank lines, the non-empty code lines match exactly.",
		"Do not rewrite identifiers, control flow, or comments. Fix only blank-line placement.",
	}, mismatches...), "\n")
}

func buildBlankLineLayout(code string) blankLineLayout {
	code = strings.ReplaceAll(code, "\r\n", "\n")
	code = strings.ReplaceAll(code, "\r", "\n")

	lines := strings.Split(code, "\n")
	layout := blankLineLayout{}
	blankCount := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			blankCount++
			continue
		}

		if len(layout.NonBlankLines) > 0 {
			layout.Gaps = append(layout.Gaps, blankLineGap{
				Before: layout.NonBlankLines[len(layout.NonBlankLines)-1],
				After:  line,
				Count:  blankCount,
			})
		}

		layout.NonBlankLines = append(layout.NonBlankLines, line)
		blankCount = 0
	}

	return layout
}

func summarizeCodeLine(line string) string {
	line = strings.TrimSpace(line)
	line = strings.ReplaceAll(line, "`", "'")
	const maxLen = 120
	if len(line) <= maxLen {
		return line
	}
	return line[:maxLen-3] + "..."
}

func validateVerificationConfig(maxIterations, consistencyPasses int) error {
	if maxIterations < 1 {
		return fmt.Errorf("max-iterations must be at least 1")
	}
	if consistencyPasses < 1 {
		return fmt.Errorf("consistency-passes must be at least 1")
	}
	return nil
}

func Verify(ctx context.Context, client *Client, originalCode, spec string, maxIterations, consistencyPasses int, stderr io.Writer, saveSnapshot VerificationSnapshotSaver) (string, error) {
	if err := validateVerificationConfig(maxIterations, consistencyPasses); err != nil {
		return spec, err
	}
	if stderr == nil {
		stderr = io.Discard
	}

	for i := 0; i < maxIterations; i++ {
		fmt.Fprintf(stderr, "\n--- Iteration %d/%d ---\n", i+1, maxIterations)

		generated, err := regenerateFn(ctx, client, spec)
		if err != nil {
			return spec, fmt.Errorf("regeneration failed at iteration %d: %w", i+1, err)
		}

		result := compareCode(originalCode, generated)
		fmt.Fprintf(stderr, "Similarity: %.1f%%\n", result.Similarity)
		if saveSnapshot != nil {
			snapshot := VerificationSnapshot{
				Iteration:     i + 1,
				Similarity:    result.Similarity,
				Spec:          spec,
				GeneratedCode: generated,
				Diff:          result.Diff,
			}
			if err := saveSnapshot(snapshot); err != nil {
				return spec, fmt.Errorf("saving verification artifacts for iteration %d failed: %w", i+1, err)
			}
		}

		if !result.Match {
			fmt.Fprintf(stderr, "Mismatch detected, refining spec...\n")
			spec, err = refineFn(ctx, client, spec, originalCode, generated, result.Diff)
			if err != nil {
				return spec, fmt.Errorf("refinement failed at iteration %d: %w", i+1, err)
			}
			continue
		}

		fmt.Fprintf(stderr, "Exact match! Running %d consistency passes...\n", consistencyPasses)
		allPassed := true
		for p := 0; p < consistencyPasses; p++ {
			fmt.Fprintf(stderr, "  Consistency pass %d/%d... ", p+1, consistencyPasses)

			regenAgain, err := regenerateFn(ctx, client, spec)
			if err != nil {
				return spec, fmt.Errorf("consistency pass %d failed: %w", p+1, err)
			}

			checkResult := compareCode(originalCode, regenAgain)
			if checkResult.Match {
				fmt.Fprintf(stderr, "PASS\n")
			} else {
				fmt.Fprintf(stderr, "FAIL (%.1f%% similarity)\n", checkResult.Similarity)
				allPassed = false
				spec, err = refineFn(ctx, client, spec, originalCode, regenAgain, checkResult.Diff)
				if err != nil {
					return spec, fmt.Errorf("refinement after consistency failure: %w", err)
				}
				break
			}
		}

		if allPassed {
			fmt.Fprintf(stderr, "\nAll %d consistency passes passed. Spec is deterministic.\n", consistencyPasses)
			return spec, nil
		}
	}

	return spec, fmt.Errorf("did not achieve a consistent exact match after %d iterations", maxIterations)
}

func extractCode(response string) string {
	response = strings.TrimSpace(response)
	if !strings.HasPrefix(response, "```") {
		return response
	}
	lines := strings.Split(response, "\n")
	if len(lines) < 3 {
		return response
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "```" {
		return response
	}
	return strings.Join(lines[1:len(lines)-1], "\n")
}
