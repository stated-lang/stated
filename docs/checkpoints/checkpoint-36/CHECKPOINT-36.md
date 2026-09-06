# Checkpoint 36: read-only adjacency sequences

Checkpoint 36 adds exactly one bounded input type,
`sequence<sequence<int64>>`, and one checked sequence expression:
“the sequence at position EXPRESSION in SEQUENCES”. It uses those general
capabilities to define neighbors in ordinary source and leaves FIFO/LIFO
scheduling, linear admission, discovery, and result publication unchanged.
There is no graph type, neighbor primitive, or graph algorithm in the evaluator.

## Representation and ownership

Nested input JSON is an array of integer arrays. Empty outer sequences and rows
are valid. Each leaf is decoded directly as an exact signed int64; scalars in the
outer array, nulls, fractions, out-of-range numbers, and deeper arrays fail with
`runtime_input` at their row or element. Only this nesting depth is admitted.

The caller owns the outer slice and every row. Execution borrows them read-only.
Row selection is constant-time and does not scan or copy the outer structure.
The selected row remains read-only while traversed. Existing `return_value`
copy-on-return performs O(row length) copying when its values cross a returned
sequence boundary, so mutating a returned sequence cannot alter the selected
caller row, a sibling row, or a later execution.

## Checked row selection

The position uses the existing int64 expression grammar and is evaluated once,
to completion, before a separately charged row access. The int64 value is
checked before conversion to a machine index. Negative, length-equal, empty,
MinInt64, and MaxInt64 positions fail with `execution_bounds`; an arithmetic or
other position failure wins before source access. Selection never clamps,
scans, supplies a default, or permits indexed writes.

The compiler emits `row_read(sequence<sequence<int64>>, int64) ->
sequence<int64>`. Whole-tree preflight checks this node even on an empty-seed
path. Its trace records the nested source identity and activation, selected row
position and length, exact position operand provenance, and—only when tracing
is enabled—a row snapshot. Traversal visits then distinguish the selected-row
identity and duplicate positions within that row. Trace-disabled runs construct
neither row nor pending-work snapshots; per-execution counters replace checkpoint
35's package-global observation hook.

## Ordinary neighbor definition

`neighbor-selection` has read-only `int64` and
`sequence<sequence<int64>>` formals and returns `sequence<int64>`. The `neighbors`
sequence concept maps the semantic `parameter`, `source`, and `result` roles to
that ordinary definition. Participant order, formal names, realization-binding
order, and vocabulary phrases are not executable identifiers.

The objective's body wording is accepted unchanged. Older collection grammar
put the source before “values”; the competing readings of “the values in the
sequence at position …” were (1) values belonging to the selected row and (2)
an unsupported scalar value-at-position phrase. The concrete grammar revision
admits `Collect the values in SEQUENCE-EXPRESSION ...`. The general rule is that
an explicit “values in” production phrase delegates its following operand to
the existing typed sequence-expression parser; it does not introduce a new
selection operation or relax other collection syntax.

## Scheduling semantics and limits

All seed admission finishes before processing. Each admitted value is recorded
before enqueue. Removal and result append precede ordinary neighbor expansion.
An invalid identifier can therefore be admitted and removed normally, then fail
with `execution_bounds` when its row is selected. That failure prevents a usable
expansion result, further enqueue, the next removal, and final collection
publication. Private stores and worklists are released, and subsequent runs are
independent.

FIFO removal is breadth-first from the admitted seeds. LIFO obeys authored
encounter-order insertion and tail removal; it is not promised to match recursive
DFS. No distance, parent, or traversal tree is produced. Runtime is not claimed
as O(V+E): every discovery decision still performs explicit linear membership
over discovered values, and ordinary row result production/copying is separately
charged.

Unsupported features remain arbitrary nesting, nested-sequence preparations,
writable rows, indexed writes, hashing, recursion, priorities, parallelism,
caching, optimization, and backend work.
