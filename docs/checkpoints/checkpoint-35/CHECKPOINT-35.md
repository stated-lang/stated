# Checkpoint 35: explicit worklist admission

Checkpoint 35 adds an optional authored admission policy to checkpoint 34's
explicit worklist processing. The approved clause creates a private, initially
empty discovered-value sequence owned by the enclosing worklist value scope.
Every seed and expansion-result occurrence goes through the same lowering
helper. That helper emits an ordinary `membership` invocation, a boolean
`bind_result` and `boolean_value` consumption, a `branch`, and—only on absence—
a discovered-store `insert` followed by `worklist_insert`.

There is no fused enqueue-if-unseen operation. The evaluator has no visited set,
cycle detector, BFS/DFS case, or hardcoded membership loop. Linear membership is
the existing `integer-sequence-membership` definition selected by the authored
`linear search` term and the sequence policy. Its candidate and discovered-store
actuals are signature checked and visible in definition-entry traces.

## Admission, scheduling, and ownership

Candidate occurrences are attempted in source encounter order and each attempt
finishes before the next starts. A true membership result follows the rejection
branch and performs no store or worklist insertion. A false result first appends
to discovered values and then schedules a distinct pending occurrence. Discovery
therefore means accepted for scheduling, not removed, processed, or expanded.
Removal never erases discovery state.

The result, discovered sequence, and worklist are separate private objects. Only
the result store is copied by `return_value`; discovered state is neither added
to completed-result resolution nor exposed to unrelated scalar observations.
Scope cleanup releases both stores and the worklist on success, source failure,
or budget interruption. Independently instantiated ordinary worklist-producing
definitions freshen their stores, worklists, binders, scopes, and control targets.

With seeds `[1]`, reference `[2,3]`, and the existing strict-above expansion,
FIFO returns `[1,2,3]` and LIFO returns `[1,3,2]`. Each value is scheduled,
removed, appended, and expanded once. In both policies, expansion of `2`
proposes `3` after it was already discovered; ordinary membership compares
against `[1,2,3]`, finds it, and suppresses the second insertion. Duplicate seed
`[1,1]` is rejected during seed loading before the first removal. Empty seeds
perform neither membership nor expansion.

## Cycles, source behavior, and failure order

Replacing only the existing `integer-selection` body by unconditional reference
copying, while retaining its identity, signature, metadata, and caller, gives a
bounded cyclic specimen for seeds `[1]` and reference `[1,2,2]`. Admission-enabled
FIFO and LIFO both return `[1,2]`: generated `1`, duplicate `2`, and all values
generated while expanding `2` are rejected. The checkpoint-34 description with
no admission keeps generating work and exhausts its budget. This difference
comes only from the authored policy; it is not implicit cycle detection.
Termination additionally requires each individual expansion to finish and the
reachable set of generated integer values to be finite.

Replacing only the membership definition body with the existing pairwise
duplicate-check computation changes bounded admission decisions while preserving
definition identity, signature, and caller. Restoring the source restores normal
results. This proves source-derived execution; it does not prove that the
replacement conforms to the membership contract, whose conformance remains
explicitly trusted.

Membership, recording, and enqueueing are ordered operations, not a transaction.
Interruption during membership records nothing. Interruption after recording but
before enqueue may leave private discovered state visible in trace evidence; it
is released without rollback. Expansion failure after removal and result append,
and interruption during a later expansion candidate, start no later admission or
removal and expose no successful final collection.

## Tracing, charges, and limits

Candidate identity is the exact source sequence identity/activation and position,
or a removed worklist occurrence identity. Traces connect it to the membership
call and decision, optional discovered insertion, worklist insertion and assigned
pending occurrence, and eventual removal. Discovered insertions include independent
post-operation contents; worklist operations include independent pending snapshots.
Rejected candidates have neither insertion.

Pending snapshots are now constructed only inside the tracing-enabled path.
Definition binding metadata introduced with checkpoint 34 likewise avoids its
trace-only reference lookups and slice allocation when tracing is disabled. A
deterministic test seam counts snapshot materialization: an untraced finite run
observes zero calls, while a traced run observes calls without changing result or
step count. Full pending and discovered snapshots copy growing state, so enabled
tracing can be expensive; this is deliberate observational cost, not evaluator
step cost. Descriptions without admission preserve checkpoint 34's results and
historical charges (117 steps for the finite specimen).

No wording correction was necessary. The approved wording unambiguously makes
both admission clauses apply to every candidate source because they precede the
shared processing clauses and name “a value,” not seeds or expansion alone. The
general rule is that a policy introduced at the worklist-computation level applies
to each candidate path explicitly wired through its shared lowering helper; prose
proximity never creates hidden state or an implicit evaluator operation.

This checkpoint adds no hashing, graph type, priority, removal-time deduplication,
arbitrary predicate or mutation syntax, parallelism, indexed write, recursion,
caching, optimization, or backend work. It establishes explicit discovery and
scheduling relationships, not general-graph BFS or DFS.
