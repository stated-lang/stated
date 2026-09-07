# Checkpoint 47 execution evidence

The tests compile each resolved composition to a standalone `main.go`, build it
in an isolated temporary directory, and reuse the binary across runtime inputs.
Generated results are compared with interpreted result type, value, semantic
step count, exact successful budget, and one-below failure.

## Required results

For seeds `[0]` and adjacency `[[1,2],[3],[3,4],[0],[]]`:

| Policy / target | Result | Exact budget | One below |
| --- | --- | ---: | ---: |
| FIFO / `3` | `[0,1,2,3]` | 212 | 211 fails |
| LIFO / `3` | `[0,2,4,3]` | 186 | 185 fails |
| FIFO or LIFO / `0` | `[0]` | 30 | 29 fails |
| FIFO / absent `9` | `[0,1,2,3,4]` | 266 | 265 fails |
| LIFO / absent `9` | `[0,2,4,3,1]` | 266 | 265 fails |

The checkpoint-36 no-stop forms return the same complete orders in 256 steps.
The historical no-admission checkpoint-34 specimen, seeds `[1]` and reference
`[2,3]`, returns FIFO `[1,2,3,3]` and LIFO `[1,3,2,3]`, each in 117 steps.
Duplicates remain independent pending occurrences.

With seeds `[0]` and adjacency `[[7]]`, target `7` returns `[0,7]` without a
row-7 selection. Target `8` reaches row 7 and fails with `execution_bounds`;
the generated subprocess emits empty stdout and matches the interpreter's
category, resolved-node reference, and authored origin. Seeds `[7]`, empty
adjacency, and target `7` return `[7]` without any row read.

## Differential and ownership coverage

The matrix includes empty seeds, duplicate seeds, duplicate neighbors,
self/cyclic edges, disconnected vertices, and multiple seeds. Admission-free
cyclic expansion is compared at a finite budget and both executions terminate
with `execution_budget`. Focused cuts exercise membership admission, the point
after discovered recording but before pending insertion, after removal, and
before neighbor expansion. Every failed standalone run must have empty stdout.

Replacing only `neighbors.txt` with the existing filtered-neighbor body changes
the generated result from `[2,0,3,1]` to `[2,3]` without changing the definition
identity, signature, or caller. Recompiling the original body restores the
original result. Tests also cover reordered formal bindings, renamed metadata,
fresh definition/worklist activations, and distinct graphs in one enclosing
computation.

An in-package generated Go harness mutates a returned result, confirms nested
inputs and seeds are unchanged, then calls `run` again and observes the original
result. AST checks require FIFO head advancement, LIFO tail slicing, separate
membership/record/insert statements, read-only row access, correctly labeled
search/worklist exits, and absence of executable binding maps, function lists,
or interpreter dispatch.

Run the verification gates from the repository root:

```sh
go test ./... -count=1
go vet ./...
git diff --check
```
