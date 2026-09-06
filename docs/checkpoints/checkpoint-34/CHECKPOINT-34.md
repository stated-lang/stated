# Checkpoint 34: explicit worklist processing

Checkpoint 34 adds one bounded processing description. It creates a private
integer worklist and result sequence, loads every seed occurrence, then uses
existing ordered repetition and targeted exit to process until empty. The
resolved tree exposes `create_worklist`, seed `traverse` and `worklist_insert`,
`worklist_empty`, `worklist_remove`, removed-value `bind_result`, result
`insert`, an ordinary `definition_instance`, returned-sequence `bind_result`,
expansion `traverse` and `worklist_insert`, and final `return_value`.

The evaluator implements only the individual representation operations. It
does not implement BFS, DFS, reachability, deduplication, cycle detection, or
definition invocation inside a worklist case. Expansion remains the existing
parameterized `values-above` sequence concept and its `integer-selection`
source definition. The removed occurrence is its structurally scoped `int64`
parameter; the fixed reference is its read-only sequence source. The
expansion's traversal binder is separate from the removed-occurrence binder.

## Schedule and representation

Both policies use an append array of distinct pending occurrences. Each
occurrence has a monotonically assigned identity and retains the provenance of
the seed or completed expansion-result occurrence that inserted it. FIFO uses
a monotonically increasing head index, so removal does not shift pending
elements. LIFO removes the array tail. There is no compaction or optimization.

Seeds are traversed and inserted in encounter order before the first emptiness
observation. A nonempty cycle removes exactly one occurrence, appends its value
once, completes one ordinary expansion call, binds its copied return, then
traverses and inserts the entire returned sequence in encounter order before
the next cycle. Consequently LIFO removes siblings in reverse insertion order;
the compiler does not reverse expansion insertion to imitate a conventional
DFS display. Duplicate values remain distinct pending occurrences.

The result records removal order and is copied before scope cleanup. Worklist
storage is a private non-result type and cannot alias an input or escape as a
writable value. Returned expansion storage survives its producer cleanup via
the existing copied return and result binding until traversal completes.

## Source behavior, failure, and bounds

With seeds `[1]` and reference `[2,3]`, strict-above expansion yields FIFO
`[1,2,3,3]` and LIFO `[1,3,2,3]`. With seeds `[1,2]` and an empty reference,
the results are `[1,2]` and `[2,1]`. Empty seeds produce `[]` without an
expansion call.

Replacing only `integer-selection`'s source body with unconditional reference
copying makes every nonempty-seed/reference execution keep producing work until
the ordinary execution budget is exhausted. Empty references still drain and
terminate. Restoring the selection body restores the finite results. This is
work scheduling evidence, not graph reachability; nontermination is allowed
and no visited state is inferred.

If expansion fails, the already scheduled removal and result append remain
private, no expansion insertion or next removal occurs, and no final collection
is published. Budget interruption is covered during seed loading, expansion,
and expansion-result insertion. Whole-tree preflight inspects expansion even
when seeds are empty. Independently freshened enclosing ordinary definitions
receive disjoint stores, binders, scopes, targets, and runtime activations.

## Tracing and charges

Node entry retains its historical one-step charge. Traversal retains its
per-occurrence charge and sequence return retains its per-element copy charge.
Each worklist creation, insertion, emptiness observation, and removal is one
new foundational node and therefore one node-entry charge; repetition retains
its cycle charge. No operation is charged by pending length, and FIFO removal
does not traverse or shift the suffix.

Trace events are emitted from actual operations. They include policy, worklist
identity and activation, occurrence identity, value, post-operation pending
contents, and insertion operands. Ordinary definition-entry events record
checked actual/formal bindings. Together these connect expansion parameters to
removed occurrences and expansion insertions to positions in a completed
producer return.

## Grammar note

No wording correction was necessary. The original approved clauses have one
interpretation under the bounded grammar: “that value” in the expansion clause
is the just-removed occurrence, while “in encounter order” modifies traversal
of the completed expansion result. The general rule is that an occurrence
reference is introduced structurally by its enclosing processing or traversal
clause and is visible only in that clause's bounded body; spelling and textual
proximity never capture a caller traversal occurrence.

The grammar adds no arbitrary statement body, assignment, public worklist type,
mutation syntax, or algorithm-specific template. Missing/unsupported policies,
bad sequence types or expansion signatures, unresolved/ambiguous references,
escaped occurrence spellings, invalid realization bindings, malformed clauses,
and trailing material are local compile-time diagnostics. Empty removal remains
an execution-state error only for a malformed executable graph.
