# Checkpoint 37: explicit target stopping

Checkpoint 37 accepts an optional authored clause between result append and
expansion:

> Stop processing if that value is equal to the target.

The complete approved FIFO wording is in `fifo.txt`; `lifo.txt` changes only the
worklist removal policy. Descriptions without the clause retain checkpoint 36's
tree, trace, results, and step costs.

## Execution order and representation

All seed occurrences first pass through the existing admission relationship.
Every loop cycle then observes emptiness, removes one occurrence, appends its
value to the private result sequence, compares that structurally bound removed
occurrence with the target, and either exits the enclosing worklist repeat or
executes ordinary neighbor expansion and admission. The matching value is
therefore published inclusively. Its expansion is not invoked, and no later
pending occurrence is removed.

The compiler lowers the clause to the existing `equality` relationship, a
`branch`, and `exit_iteration` targeted at the freshly allocated worklist repeat.
It does not change `worklist_remove`, row selection, expansion, or worklist
storage operations. Existing whole-tree preflight validates the target before
execution and crosses no ordinary definition boundary. Normal value-scope
return and cleanup still run after a successful local exit, so the exit cannot
terminate a caller or sibling traversal, repetition, or worklist.

The left equality operand and result append both retain the removed occurrence's
identity, worklist source, source activation, and binder activation. The right
operand is one existing context `int64` reference or one explicitly prepared
`int64` result. Inline computed targets remain unsupported. A preparation is
eager and executes once before any worklist state is initialized; each comparison
reuses its result binding.

For each nonmatching removed value the optional clause adds two steps: one
branch and one exact-int64 comparison. A match adds the targeted-exit step as
well and skips the complete expansion subtree. Trace collection does not alter
these costs.

## Failure boundary

Stopping is an authored runtime boundary, not a preflight boundary. With seeds
`[0]` and adjacency `[[7]]`, target 7 returns `[0,7]`: 7 is removed and appended,
then equality prevents its invalid row access. Target 8 expands 7 and fails with
`execution_bounds`, publishing no successful partial result. Seed `[7]`, empty
adjacency, and target 7 similarly returns `[7]` without a row selection.

Budget interruption after removal, after append, or after comparison but before
expansion exposes no successful result. Private partial stores and worklists are
released, and a later execution starts independently. Unsupported or deferred
expansion children are rejected by whole-tree preflight with zero evaluator
steps even when the first seed would match.

## Resolved checkpoint-36 review findings

The original row-selection parser recognized the prefix “the sequence at
position” and returned immediately. For a context input whose complete declared
form was the same wording, two interpretations were eligible: (1) the bounded
`row_read` expression and (2) the already-declared sequence reference. The
revision collects both before selecting and reports a `reference` ambiguity.
The general rule is ambiguity before type filtering or parser priority: every
eligible declaration and bounded syntax interpretation competes, and exactly
one must remain.

The `row_read` evaluator now constructs its trace event, row snapshot, and
position-provenance activation lookup only inside the trace-enabled path.
Results and charges are unchanged, and traced provenance remains complete.

## Semantic limits

FIFO alone determines removal order. Admission alone suppresses repeated values
at insertion time. The explicit equality clause alone determines early
termination. Without admission, repeated occurrences remain distinct until the
authored stop is reached. Linear discovered-value membership still does not
establish an overall `O(V+E)` implementation.

This checkpoint adds no automatic search, boolean worklist result, arbitrary
predicate, shortest-path distance, parent tracking, worklist policy, hashing,
indexed write, recursion, caching, optimization, or graph-specific runtime
operation.
