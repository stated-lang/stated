# Checkpoint 33: parameterized integer concepts

Checkpoint 33 admits one bounded integer-concept relationship with semantic
participants `parameter: int64`, `source: sequence<int64>`, and `result: int64`.
The public declaration `the lower-bound position of PARAMETER in SEQUENCE`
selects `direct-full-lower-bound` through vocabulary realization metadata. Go
does not inspect the phrase, definition ID, algorithm name, formal names,
participant order, or binding order to select an implementation, and there is
no search registry or new evaluator operation.

The parameter uses the existing complete bounded scalar-expression grammar,
including structurally scoped `that value` in a reached collection occurrence.
The source uses the existing eligible read-only sequence-reference grammar:
context and ordinary formals, prepared sequences, and eligible completed
results. A computed sequence expression must first be explicitly prepared.
Candidate discovery precedes type filtering, so unresolved and ambiguous
references remain local diagnostics rather than overload selection.

## Lowering and execution placement

At each reached use, the resolver produces four explicit relationships:

1. lower the parameter expression at the consumer site;
2. resolve the existing sequence source without copying it;
3. bind the one completed parameter result to a fresh `int64` actual and clone
   the vocabulary-selected ordinary definition with signature-checked bindings;
4. bind the definition's completed `int64` result to the existing semantic
   consumer, such as collection insertion, comparison, arithmetic, return, or
   initializer.

Runtime therefore evaluates the parameter once, then enters the definition.
Each reached occurrence creates a fresh activation with private length,
interval, midpoint preparation, accumulator, scope, and exit target. Repeated
inline calls are neither cached nor lifted. A retained occurrence completes its
inner search and insertion before the outer traversal continues. A rejected or
conditionally skipped occurrence performs no call, length observation, or
indexed read. Explicit preparation remains eager and its later references reuse
one completed result.

The sequence is borrowed read-only. Passing it does not copy, sort, validate, or
traverse it. Sortedness remains the caller's precondition. Returned collections
retain their existing fresh-store and publication rules; failure never publishes
a partial collection or integer.

## Source-derived behavior and provenance

The approved batch maps `[0,3,4,10]` over `[1,3,3,3,7,9]` to `[0,1,4,6]`.
Four ordinary `direct-full-lower-bound` activations receive the occurrence
targets. Their grouped reads are `3,1,0`; `3,1,0`; `3,5,4`; and `3,5`.
Each activation observes the stored source length once and performs no traversal
of that source. The outer four visits continue after the inner exits. Existing
result-binding and `insert` trace operands connect every appended value to its
completed search result semantic ID and activation.

Computed-target evidence additionally forms four exact, activation-specific
chains: each `integer-double` return names its produced scalar source and
activation; the corresponding `integerParameter` binding carries that same
source, activation, and value; and the following search activation records that
binding as its actual target formal with the same received value. Matching
requires this full chain, so an unrelated earlier return cannot satisfy a later
search assertion.

For a prepared copy, one `integer-sequence-copy` activation and producer
traversal complete before outer traversal. Every search length/read names the
same returned copy identity and activation, while search state activations are
independent. The producer does not rerun per target. Inputs remain unchanged.

Replacing only `direct-full-lower-bound-definition.txt` with the retained
count-initialized body leaves concept metadata, caller, signature, and outputs
unchanged, but replaces four direct length observations with four independent
six-element count traversals. Restoring the direct body restores four length
observations and no search-source traversal. Tests also rename the concept
phrase and identity, result-reference form, participant metadata order,
definition/formal identities, and realization binding order without production
changes. This is evidence that the caller consumes ordinary source, not a
compiler-selected search strategy.

## Composition, failures, and boundaries

Parameterized integer concepts use the same scalar grammar in explicit
preparation, conditional operands, ordinary scalar returns, checked arithmetic,
and computed initialization/observation. They do not broaden other reference-
only positions or expose public direct `Return` syntax. `that position` is the
concept-specific prepared-result reference; generic scalar preparation forms
remain available. Preparations private to the search body, including length and
midpoint results, cannot collide with or escape into the caller.

Tests cover parameter overflow before definition entry, failure inside an
invoked definition, interruption after search completion but before insertion,
eager prepared-call failure, skipped calls, and whole-tree preflight of an
unreached call. They also cover malformed/trailing text; missing, incompatible,
unresolved, and ambiguous operands; invalid result signatures; all realization
binding errors; implicit caller-input capture; escaped internal preparation
references; two independently freshened enclosing ordinary instances;
repeatability; continuation; and mutation isolation.

Checkpoint 32 changed indexed-read diagnostic precedence as a consequence of
sharing sequence observation resolution with length: an unprepared computed
sequence source now receives the local `type` diagnostic requiring explicit
preparation before its inner realization is considered. This checkpoint records
that behavior and does not alter runtime operand order: indexed read still
completes its position, charges the access boundary, then resolves and reads the
source.

For an already materialized source of length `n` and `m` retained targets, the
direct-length batch performs O(m log(n+1)) search work, plus outer traversal and
publication. Input decoding, parsing, compilation, and explicit source
production are separate costs. There is no cross-call sharing or automatic
reuse, and no new type, arithmetic, search primitive, arbitrary arity,
assignment, pair preparation, indexed write, recursion, cache, optimization, or
backend work.
