# Checkpoint 44: standalone Go scalar-and-sequence backend

Checkpoint 44 adds `engineering.CompileGo`, a bounded backend over the existing
resolved `Composition`. It emits a standalone `main` package and does not parse
the description again, select behavior by definition or vocabulary spelling,
serialize the graph, import this module, call `Execute`, or contain runtime node
dispatch.

## Supported resolved subset

The complete executable tree must contain only these node kinds and their
existing contracts:

| Area | Resolved nodes |
| --- | --- |
| scopes and order | `value_scope`, `bind_result`, `sequence`, `definition_instance` |
| scalar values | `integer_literal`, `integer_value`, `return_integer` |
| arithmetic and observations | `checked_add_value`, `checked_subtract_value`, `sequence_length`, `indexed_read` |
| sequence state | `create_store`, `insert`, `return_value`, `traverse` |
| tabulation control | `repeat`, `greater_than`, `branch`, `exit_iteration` |
| nonadjacent aggregation | `create_accumulator`, `checked_add_store` |

Inputs and published results are limited to `int64` and `sequence<int64>`.
Checked division, booleans as root results, pair state, nested sequences, row
selection, accumulators other than the required integer sum, relative traversal,
search/membership, worklists, traversal exits, and all other language operations
remain unsupported.

Validation walks `items`, `test`, `then`, and `else`, including unselected
alternatives, before returning source. An unsupported node produces a
`backend_unsupported` diagnostic with its resolved-tree path and authored origin;
the returned artifact is nil. There is no interpreter fallback.

## Lowering and identities

Every resolved node becomes one statically called Go function. Its name combines
a sanitized resolved semantic identity (or binder/store identity, with the kind
as the final fallback), deterministic preorder, and a hash of the resolved-tree
path. This makes names deterministic and collision-free within an artifact.
Children are direct function references fixed at emission time; foundational
runtime helpers contain charging, checked arithmetic, typed cells, lexical frame
lookup, input decoding, and diagnostics, but no graph traversal or operation
dispatch.

An ordinary definition instance emits a direct call to its resolved body with a
fresh lexical frame. Resolver-prefixed local identities name its binders, stores,
and scopes, while resolved actual references continue through the caller frame.
Consequently repeated instances cannot share private state. Private stores own
their append slices, and `return_value` allocates and semantically charges the
existing element-by-element copy boundary.

Emission preserves authored/direct graph order: operands and explicit
preparations complete left-to-right, only the selected branch runs, an indexed
position completes before its source is accessed, recurrence returns before
append, repetition exits only its resolved owner frame, and the final observation
runs after repetition completion. No preparation, copy, or repeated computation
is optimized away.

## Interfaces

Emit through the public CLI:

```sh
mkdir -p /tmp/nonadjacent
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-42/self-contained.txt \
  -context docs/checkpoints/checkpoint-42/self-contained.context.json \
  -vocabulary docs/checkpoints/checkpoint-42/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -emit-go /tmp/nonadjacent/main.go
```

The API equivalent is `engineering.CompileGo(composition)`, where `composition`
is the same public `*engineering.Composition` returned by `Compile` and accepted
by `Execute`.

Build and run an emitted program independently:

```sh
cd /tmp/nonadjacent
go build -o program main.go
printf '%s\n' '{"input":[4,7,4,8,7]}' | ./program
printf '%s\n' '{"input":[4,7,4,8,7]}' | ./program -steps 260
```

The program reads one JSON object from standard input. `-steps N` selects the
semantic execution budget and defaults to 100000. On success, stdout contains
one object with `result_type`, `result`, and `steps`. On failure, stdout is empty,
stderr contains one structured diagnostic, and the exit status is nonzero.
Integer elements decode directly into `int64`; floating-point intermediates are
never used.

See [EXECUTION.md](EXECUTION.md) for subprocess results, order and budget
comparisons, source replacement, and verification commands.
