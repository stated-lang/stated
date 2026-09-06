# Checkpoint 30: source-defined binary lower-bound search

Checkpoint 30 admits one bounded transition application frame in addition to
the historical state-only and state-plus-sequence frames:

`(state, source, parameter) -> state`, where `source` is
`sequence<int64>`, `parameter` is a fixed `int64`, and state/result are the
same supported state type. The approved use has pair state. Its authored form
is `using lower-bound narrowing in SEQUENCE for TARGET`. Both fixed operands
must resolve as existing references; context values, ordinary-definition
formals, and completed explicit preparations qualify. They resolve outside the
repeat node and every invocation receives the same bindings. Realization
metadata maps semantic roles to ordinary formals, independent of declaration
or binding order and independent of names.

The ordinary transition in `lower-bound.txt` is the approved source verbatim.
It prepares the midpoint once as
`lower + halved(upper - lower)`, reads the sequence once there, compares the
fixed target with the returned element, and constructs exactly one selected
pair. Equality takes the otherwise branch and replaces the upper bound, so the
algorithm continues to the first duplicate. The surrounding authored guard
tests `upper > lower`; no search operation or algorithm-name dispatch exists.

Each successful update publishes, in order, the midpoint operations and bind,
one indexed read, the target/element comparison, one selected pair, the
ordinary return/result bind, and one atomic accumulator replacement. Pair
replacement trace records the exact completed result source and activation.
The following guard reads that replacement through the same accumulator
identity and activation. Failed components never publish a pair or replacement.

## Correctness evidence

Tests use an independently written linear lower-bound oracle over a seeded
corpus of sorted sequences, targets, and valid subintervals. For every update,
they independently check that midpoint is inside the old nonempty interval,
the new interval is contained in the old interval, width strictly decreases,
and exactly one indexed read occurred. Update count is bounded by an
integer-only independent computation of `floor(log2(n)) + 1` for nonempty
initial width `n`.

The required duplicate case evolves `(0,6) -> (0,3) -> (0,1) -> (1,1)`, reads
positions `3,1,0` with values `3,3,1`, performs three transitions and four
outer guards, and returns position `1`. Target `4` evolves
`(0,6) -> (4,6) -> (4,5) -> (4,4)` and reads `3,5,4`. Tests also cover targets
outside the values, all equal values, singleton present/below/above, empty
sequence, empty nonempty-source subinterval, `(2,5)`, and int64 extremes.

Changing only the transition source to `Return the input interval.` makes a
nonempty interval exhaust its budget without midpoint arithmetic or reads;
an empty interval returns immediately. Restoring the source restores all
lower-bound results. A separate test renames the term and all ordinary formals,
reorders term participants and realization bindings, and succeeds without a
production-code change. Two enclosing ordinary instances prove fresh scopes,
binders, transition graphs, activations, exit targets, fixed bindings, caller
continuation, and isolation.

## Ambiguity repair

The concrete probe retains the original phrase `that computed value`. After two
scalar preparations it denotes two scalar declarations, while vocabulary also
makes `that computed` a complete sequence-concept prefix whose source is
`value`. Previously the family-local scalar ambiguity prevented the outer
cross-grammar probe from seeing that family. Candidate handling now reports all
three declarations: the sequence concept and both scalar preparations.

No wording revision was made: the ambiguity is real and must be rejected, so
rewriting the authored program would hide the defect. The general rule is that
candidate families are collected independently and merged before selection;
an ambiguity diagnostic inside one family must not silently eliminate that
family. The approved checkpoint-30 wording itself has no demonstrated
ambiguity. Hyphenated authored term forms are admitted as ordinary word tokens
to preserve the specified `lower-bound` spelling.

## Boundaries

Sortedness and `0 <= lower <= upper <= length` are caller preconditions. The
runtime neither scans to validate them nor sorts input, and does not claim
comprehensive invalid-interval validation. Existing bounds and checked
arithmetic failures remain observable. There is no binary-search evaluator,
midpoint primitive, hidden traversal, new type, arbitrary arity, assignment,
indexed write, sorting, membership conversion, recursion, caching,
optimization, or backend work. Historical transition frames and step costs are
unchanged.
