# Checkpoint 38: append-only source-defined tabulation

Checkpoint 38 accepts both approved descriptions:

> Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using Fibonacci continuation. Return the completed table.

> Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using position addition. Return the completed table.

The recurrence phrases are vocabulary entries with ordinary composed
definitions. Both use the existing `sequence<int64> + int64 -> int64` frame,
whose semantic roles are `source` (the completed table), `parameter` (the next
zero-based append position), and `result` (the next integer). Definition and
binding order are irrelevant. No Go switch examines a recurrence name.

## Resolved architecture

The source resolves to a `value_scope` containing `create_store`, seed
`traverse` plus `insert`, `repeat`, and `return_value`. Each repeat cycle binds
one `sequence_length`, compares requested length `greater_than` current length,
and either targets `exit_iteration` or invokes the ordinary definition. A
second `bind_result` makes the completed `int64` visible to exactly one
`insert`. Thus initialization, guard, invocation, binding, append, and return
are all exposed in the representation.

The store is private to its value-scope activation. Passing its
`sequence<int64>` capability to a definition does not copy the growing table:
ordinary definition source can traverse, observe length, and perform checked
indexed reads, but the grammar cannot obtain a writable store reference. The
only append node remains outside the invocation and cannot run until the
definition returns successfully. Definition-local scopes also prevent implicit
capture of a caller table. Whole-tree preflight crosses definition instances,
even if the first guard will exit.

Input sequence slices are read-only. Seeds cost `O(S)` time and `O(S)` table
space to copy once. Each extension adds the source-defined recurrence cost and
one amortized `O(1)` append; there is no per-invocation table copy. Returning
costs `O(N)` time and `O(N)` result space for the required ownership copy.
Trace-disabled execution constructs neither table snapshots nor trace-only
binding provenance. A caller may mutate the returned slice without affecting
inputs, later executions, or definition templates.

## Failure and control boundaries

Checked-read bounds, checked arithmetic overflow, budget exhaustion during a
recurrence, and interruption after result production but before append publish
no successful sequence. Earlier private appends may have occurred, but scope
cleanup discards them. A later execution creates an independent store. If the
guard fails initially, invalid runtime reads are not performed, though their
structure is still preflighted.

An invocation for position `k` observes table length `k`; reads see only the
entries already present. With seeds already at or beyond the request, or with a
nonpositive request, every seed is returned without truncation and no
recurrence is entered.

Checkpoint 37's remaining control evidence is also covered: a stopping
worklist definition is invoked from inside an actual caller traversal. Its
targeted exit ends only its own repeat, after which the caller processes its
next occurrence. Existing diagnostics still reject exits targeting a traversal
or repeat across an ordinary-definition boundary.

## Concrete wording correction

An early explanatory draft said, “the recurrence receives the table and its
position.” That admitted two readings: the position of the last completed
entry, or the position about to be appended. The revision is, “the recurrence
receives the completed table and the zero-based position of the next append.”
The general grammatical rule is that role-bearing participant phrases denote
one explicit semantic role at their use site; temporal or positional roles are
not inferred from proximity or a recurrence name.

## Deliberate limits

This adds no assignment, arbitrary result name, argument record, indexed
replacement, map, hashing, recursive memoization, cache, algorithm-specific
sentence template, Fibonacci evaluator, recurrence-specific loop, writable
table capability, backend, graph operation, arbitrary type nesting, or new
arithmetic syntax. It establishes sequential append-only tabulation only.
