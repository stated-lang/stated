# Checkpoint 31: computed initial states

Checkpoint 31 lets the existing repetition and sequential-accumulation forms
initialize their state from the existing structured scalar-expression grammar.
An initializer may therefore be an int64 or pair reference, checked arithmetic,
a supported unary scalar concept, an indexed read, or an immutable pair
constructor, provided its result exactly matches the transition state type.
Sequence and boolean states remain unsupported.

There is one shared lowering relationship. A direct reference still feeds
`create_accumulator` directly, preserving the historical graph, charges, and
budget boundaries. A computed expression instead executes once, binds its
completed result through the existing typed `bind_result` node, and only then
executes the same `create_accumulator`. Explicit preparations enclose this
relationship, so their completion precedes initialization. No new runtime
initializer or algorithm node was added.

Repetition retains its pre-update or historical post-update control schedule;
sequential accumulation retains its source traversal and post-update stopping
schedule. Both merely begin those established schedules after the shared
initialization relationship completes. Empty traversals and false first guards
therefore still initialize. A failed initializer cannot create state, enter
control, publish a prefix, invoke a transition, or publish a final result.

## Full-sequence lower bound

`full-lower-bound.txt` is the approved public description verbatim. It counts
the supplied sequence once and constructs `(0,count)` in authored source as:

`the pair consisting of the difference of one and one using checked subtraction and that number`

The existing subtraction supplies zero; no zero literal or special search
initializer exists. The existing source-defined lower-bound transition then
operates on that computed pair. The public context contains exactly the
read-only sequence and int64 candidate—no externally supplied interval or
historical fixture inputs.

For `[1,3,3,3,7,9]` and target `3`, count returns `6`, the initializer constructs
and binds `(0,6)`, accumulator creation consumes that exact binding, transition
states are `(0,3)`, `(0,1)`, `(1,1)`, reads occur at `3,1,0`, and the result is
`1`. Empty input still counts, constructs and binds `(0,0)`, creates the
accumulator, evaluates one false guard, performs no transition/read, and returns
`0`.

`full-lower-bound-definition.txt` places the same description in an ordinary
two-formal sequence-plus-int64 definition returning int64. The definition uses
only its sequence and target formals. Signature-focused tests instantiate it
twice with different values and prove separate count sources, initializer
bindings, accumulators, transition graphs, scopes and exits, plus caller
continuation and repeat-run independence. No public search noun phrase was
added.

## Provenance and prepared consistency

Trace operands now expose `reference_activation`, the activation that owns the
resolved binding, in addition to the already recorded value-source identity and
activation. This is the missing general provenance relationship for repeated
static binders. Each indexed-read position is matched to exactly one midpoint
binding in the same invocation. Each replacement targets the exact completed
transition result binder and activation. The terminal guard reads the final
pair through the same accumulator identity and activation as the last
replacement.

The prepared-source specimen executes one sequence copy, counts that returned
sequence, derives its interval from that count, and searches that same returned
identity. Count visits and indexed reads match the preparation result identity
and activation. Replacing only the copy definition's source with the existing
distinct-sequence body changes `[1,1,3,5]` from length/result `4/2` to `3/1`;
both interval length and searched contents follow the replacement result.

## General and failure evidence

Tests separately cover integer repetition initialized by an ordinary doubling
definition, integer accumulation initialized by checked addition, and pair
accumulation initialized by an authored pair constructor. They cover empty
accumulation, initially false pre-update repetition, and mandatory first update
for historical post-update repetition. Each initializer runs once.

Failures cover initializer overflow, first and second pair-component failures,
initializer indexed-read bounds, and budget interruption after a complete
initializer result but before accumulator creation. Pair construction remains
atomic. Independent whole-tree preflight probes establish that both initializer
and false-guard-skipped continuation are inspected at zero steps.

No approved wording was revised because no ambiguity exists in it. The
diagnostic probe's original `the initial value` deliberately denotes both an
input declaration and a unary-concept form; both candidates are reported before
type filtering. Rewriting it would hide a real ambiguity, so there is no revised
form. The general rule remains: collect all visible declaration/concept
candidates before selection and reject ambiguity locally.

## Boundaries

There are no pair preparations, assignments, arbitrary names or arity,
signature proliferation, new arithmetic/types, binary-search initializer,
search evaluator, caching, optimization, validation scan, sorting, recursion,
indexed writes, or backend changes. Sortedness remains a caller precondition.
