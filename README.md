# revibe

`revibe` is a Go CLI that performs "reverse vibe coding":

1. Read a source file.
2. Ask Claude to produce a precise Markdown specification for that file.
3. Regenerate the code from the spec.
4. Compare regenerated code with the original.
5. Refine the spec until the regenerated code matches exactly across multiple consistency passes.

The goal is not to summarize code. The goal is to produce a spec that is precise enough for an LLM to reproduce the original source file as faithfully as possible.

## Requirements

- Go `1.26`
- Access to Anthropic, either:
  - Direct API with `ANTHROPIC_API_KEY`
  - Vertex AI with `CLAUDE_CODE_USE_VERTEX=1`

## Authentication

`revibe` supports two auth modes.

### Direct Anthropic API

This is the default mode when `CLAUDE_CODE_USE_VERTEX` is not set.

```sh
export ANTHROPIC_API_KEY=your_key_here
```

### Vertex AI

If `CLAUDE_CODE_USE_VERTEX` is set, `revibe` uses Vertex auth.

```sh
export CLAUDE_CODE_USE_VERTEX=1
export ANTHROPIC_VERTEX_PROJECT_ID=your_gcp_project
export CLOUD_ML_REGION=your_region
```

## Build

```sh
go build -o revibe .
```

## Usage

Basic usage:

```sh
./revibe [flags] <source-file>
```

Examples:

Write the final spec to a file:

```sh
./revibe -o myfile.spec.md "/absolute/path/to/source.go"
```

Print the spec to stdout and capture verification logs separately:

```sh
./revibe "/absolute/path/to/source.go" > myfile.spec.md 2> myfile.verify.log
```

Skip verification and only generate the first spec:

```sh
./revibe -no-verify -o myfile.spec.md "/absolute/path/to/source.go"
```

Increase refinement attempts:

```sh
./revibe -max-iterations 20 -o myfile.spec.md "/absolute/path/to/source.go"
```

Require more consistency passes:

```sh
./revibe -consistency-passes 5 -o myfile.spec.md "/absolute/path/to/source.go"
```

Override the model:

```sh
./revibe -model "your-model-name" -o myfile.spec.md "/absolute/path/to/source.go"
```

Save intermediate verification artifacts:

```sh
./revibe -o myfile.spec.md -save-specs-dir saved-specs "/absolute/path/to/source.go"
```

## Flags

- `-o` - write the final spec to a file instead of stdout
- `-no-verify` - skip verification entirely
- `-max-iterations` - maximum refinement iterations, default `10`
- `-consistency-passes` - required exact-match passes after the first match, default `3`
- `-save-specs-dir` - save verification artifacts for each iteration
- `-model` - override the Claude model
- `-max-tokens` - maximum output tokens per API call, default `128000`

## Output Behavior

- The generated spec goes to `stdout` unless `-o` is used.
- Progress, similarity, refinement, and verification logs go to `stderr`.
- A successful verified run exits `0`.
- If verification does not achieve a consistent exact match, the command exits non-zero.

## What Verification Does

For each iteration, `revibe`:

1. Regenerates code from the current spec.
2. Compares it to the original source.
3. If it differs, asks Claude to refine the spec.
4. Once it gets an exact match, it reruns regeneration for `N` consistency passes.

The verifier also includes extra blank-line mismatch guidance when the generated code is semantically identical but formatting differs only by blank-line placement.

## Saved Verification Artifacts

When `-save-specs-dir` is set, `revibe` saves one set of artifacts per verification iteration.

Example filenames:

- `iteration-01-similarity-67.0.spec.md`
- `iteration-01-similarity-67.0.generated.go.txt`
- `iteration-01-similarity-67.0.diff.txt`

Each iteration stores:

- The spec used for that iteration
- The regenerated code produced from that spec
- The diff against the original source

Notes:

- The generated code snapshot is saved as `*.generated.<ext>.txt` on purpose, so language tooling like `go test ./...` does not try to compile saved artifacts in your repo.
- If an iteration is an exact match, the `.diff.txt` file may be empty.
- Reusing the same save directory can overwrite files from a previous run if the iteration number and similarity are the same.

## Quick Start

Generate and verify a spec for a Go file:

```sh
./revibe -o myfile.spec.md -save-specs-dir saved-specs "/path/to/file.go"
```

After the run:

- `myfile.spec.md` contains the final spec
- `saved-specs/` contains the intermediate specs, generated code snapshots, and diffs

## Smoke Test

A live smoke test script is included:

```sh
./scripts/smoke-test.sh
```

It will:

1. Build `revibe`
2. Run it against `testdata/hello.go`
3. Write the resulting spec and log into a temporary directory

The script requires valid Anthropic or Vertex credentials in the environment.

## Development

Run the normal verification suite from the repo root:

```sh
go test ./...
go vet ./...
go build ./...
```

## Caveats

- Claude is not fully deterministic even at temperature `0`, so verification and refinement are essential.
- Large or structurally complex files can take multiple iterations.
- External API latency can make analysis or refinement slow.
- Some runs may still fail to converge within the configured iteration limit.
