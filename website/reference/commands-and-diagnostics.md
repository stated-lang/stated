---
title: Commands, execution, and diagnostics
description: Build, inspect, execute, emit Go, trace, budget, streams, exit status, and failures.
---

# Commands, execution, and diagnostics

## Beginner project compiler

```sh
go build -o /tmp/defdesc-build ./cmd/defdesc-build
/tmp/defdesc-build -source PROJECT.ce -output EXECUTABLE
```

The compiler reads the self-declaring project document, loads the embedded maintained package, emits a temporary standalone Go program, and invokes `go build`. It reads no sibling context or package file from the project directory.

## Broader inspection and execution CLI

```sh
go run ./cmd/describe \
  -source PROGRAM.ce \
  -context CONTEXT.json \
  -vocabulary VOCABULARY.json \
  -profile PROFILE.json
```

Inspection mode prints the resolved composition. Add `-execute -inputs INPUTS.json` for interpreter execution. Add `-trace` only with interpreter execution. Use `-emit-go OUTPUT.go` instead to emit a standalone main package. `-steps N` supplies a positive semantic budget; default `100000`.

The public executable is still named `defdesc-build`, and the broader tool is `describe`, because those are current package/command names. The public language name is Stated.

## Generated process contract

Generated programs accept no positional arguments and only optional `-steps N`. They read all standard input as exactly one JSON object. Success exits 0, writes one result object plus newline to stdout, and leaves stderr empty. Failure exits nonzero, leaves stdout empty, and writes one diagnostic object plus newline to stderr.

Result objects contain `result_type`, `result`, and `steps`. Semantic steps are deterministic work units, not time or machine instructions. Both engines stop before a step that would exceed the budget: exact `N` succeeds and `N-1` fails for a run that normally reports `N`.

## Diagnostic categories

| Boundary | Representative categories | Meaning |
| --- | --- | --- |
| command/files | `usage`, `io`, `build` | bad flags, missing file, Go tool failure |
| metadata/source | `metadata`, `definition_source`, `term`, `syntax`, `reference`, `type` | package shape, grammar, resolution, typing |
| interpreter/backend preflight | `execution_unsupported`, `execution_deferred`, `backend_unsupported` | accepted metadata or tree is not executable in that engine |
| runtime | `runtime_input`, `execution_overflow`, `execution_bounds`, `execution_budget` | exact input, arithmetic, indexing, or step failure |

Diagnostics include a category, message, and origin information. Generated and interpreted diagnostics share category and relevant meaning, but byte-identical JSON formatting is not claimed.

## Tracing

Interpreter `-trace` records semantic events without changing result or step count. Generated programs do not support traces, and the release runner does not claim trace equivalence.
