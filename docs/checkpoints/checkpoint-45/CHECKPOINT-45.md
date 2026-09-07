# Checkpoint 45: static Go bindings and structured control

Checkpoint 45 changes only the lowering of the checkpoint-44 standalone Go
subset. The accepted resolved node kinds, source-selected definitions, runtime
input and result types, semantic charges, diagnostics, and rejection policy are
unchanged.

## Static lowering

`engineering.CompileGo` resolves every reference against an emission-time
lexical scope and assigns a deterministic typed Go identifier. That scope exists
only inside the compiler. It is not serialized into the artifact. Generated
execution therefore has no string-keyed value environment, parent-frame walk,
scope-name lookup, tagged result union, node-function scheduler, or per-node Go
function.

The generated representations are:

| Resolved value | Generated representation |
| --- | --- |
| integer input, literal, result binding, traversal occurrence | `int64` local or parameter |
| condition result | `bool` local |
| input, immutable result binding, private collected sequence | `[]int64` local or parameter |
| private sum accumulator | mutable `int64` local in its owner block |

Private store and accumulator locals are allocated in their statically resolved
owner block. `create_store` initializes a fresh empty slice on each activation.
`return_value` still performs and charges the element-by-element publication
copy. A sequence passed read-only into an inlined ordinary definition is the
same slice header; no invocation-boundary table copy was added.

Ordinary definitions are structurally inlined. Their actual references were
already resolved by the front end, and the emitter validates those bindings at
the call site. An explicit lexical block is emitted for each invocation, so
private locals are fresh for repeated calls and independently instantiated
definitions cannot share storage. Generated comments record the definition
identity at every inlined call boundary.

## Structured control

Ordered activities become statements in resolved order. Conditions become Go
`if` statements, traversals become `range` loops, and guarded repetitions become
`for` loops. Each repetition gets a deterministic label. An
`exit_iteration` becomes `break <resolved-label>`, so an inner repetition exit
cannot terminate an enclosing traversal or repetition.

Every node-entry charge remains immediately before that node's lowered work.
The additional checkpoint-44 charges for repetition cycles, traversal visits,
sequence-length observation, indexed access, checked-subtraction validation,
and each returned element remain at the same semantic boundaries. No
preparation, branch, copy, or repeated computation is moved or removed.

Generated relationship comments have these forms:

```go
// binding nextPosition15 -> v_017_nextPosition15_bound
// loop target tabulation13 -> v_015_tabulation13_loop
// definition fibonacci-recurrence is structurally inlined with resolved actual bindings
```

Only the foundational `runtime` step counter, diagnostics and JSON helpers, and
checked `int64` arithmetic helpers remain dynamic. They do not represent source
bindings, scopes, control flow, node kinds, or evaluation results.

## Determinism and rejection

Identifiers use resolved identities plus deterministic emission order. The same
composition emits byte-identical gofmt-formatted source. Validation still walks
the whole tree, including unselected alternatives, before returning source.
Emission also rejects a reference, owner, or loop target that cannot be resolved
statically, returning `backend_unsupported` and no partial artifact. There is no
checkpoint-44 scaffold fallback.

See [EXECUTION.md](EXECUTION.md) for differential and structural evidence.
