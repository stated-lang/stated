# Checkpoint 13 — typed sequence preparations

Checkpoint 13 extends the existing eager preparation relationship to the
existing `sequence<int64>` concepts. It adds no new algorithm, operator,
concept signature, naming facility, assignment, or scheduler.

## Shared typed representation

A parsed preparation is one declaration containing its existing concept
expression, declared result type (`int64` or `sequence<int64>`), vocabulary
term and result forms, source/result origins, and a distinct diagnostic ID.
Resolution produces the same `resolvedPreparation` shape and the same outer
`bind_result` chain for both types. Reversely folding that chain gives written
order: each producer completes once before its returned binder becomes visible
to the next producer or final computation.

References are selected by the existing lexical rule: exactly one admitted
declaration, followed by type checking. Context inputs and all visible
preparations compete before type compatibility is considered. A declaration
is appended only after its expression has parsed, so it cannot see itself;
only later preparations and the final computation can see it. Definition-body
parsers have isolated declaration lists, so results cannot escape a definition.
Nested sequence expressions retain their existing local result visibility and
export only the outer prepared result.

## Lifetime, reuse, and ownership

An existing sequence definition collects into a private mutable store. Its
existing `copy_on_return` boundary copies values to a returned runtime sequence;
producer cleanup can therefore release the private store before `bind_result`
publishes the completed sequence. A binder read supplies read-only access to
that returned value. Several consumers name the same semantic binder and see
the same runtime result provenance; this is semantic binding reuse, not a claim
of pointer-level sharing.

Copies remain where the established runtime already requires them: a sequence
producer copies its private store on return, and a fresh final collection has
its own private store and copy-on-return result. No copy elision was added.
Inputs stay read-only, consumers do not mutate prepared values, and repeated
runs/definition instances allocate independent activations and local IDs.
The mutable phrase “the collected sequence” still resolves only through the
existing store scope; preparing “those values” does not redirect it.

Unprepared nested sequence expressions still receive their existing placement
around the activity that consumes them. Inline computed integers still execute
at each guarded point of use. Preparation does not cache, hoist, deduplicate,
or alter either behavior.

## Grammar correction carried from checkpoint 12

Original pressure point: a declared context form such as “the input” occurred
inside prose that also required the noun “values.” The accepted revision permits
one optional trailing noun in “the input sequence values” when the selected
context declaration is a sequence. Competing interpretations were (1) make
“sequence” part of every context form, or (2) treat it as an optional type noun.
The general rule is (2), only for a declared sequence input; a repeated noun is
rejected. If “the input” and “the input sequence” are both declared forms, both
remain lexical candidates and the reference is ambiguous. Type compatibility
does not choose one. Prepared result forms such as “those values” and “that
copy” are already complete noun phrases, so collection/aggregation does not
require another “values.”

## Evidence and boundaries

`sequence_preparations_test.go` covers all four approved specimens, nested
distinct/copy/count composition, passing a prepared sequence through ordinary
formal/result binding, empty prepared/final sequences, cleanup and provenance,
input/result independence, source-body replacement, nested-definition
freshening, ambiguity/scope/type failures, overflow, budget failure, and
preflight of an unused sequence preparation. `composition_gaps_test.go` now
requires the checkpoint-12 selection comparisons and checks their provenance
against the actual count binding; freshening discovers preparation declarations
from outer `bind_result` structure rather than generated-name substrings.

Remaining restrictions are intentional: preparations still admit only existing
integer and sequence concept expressions and fixed vocabulary result forms.
There are no booleans, arbitrary names, assignments, general statements,
mutation syntax, dependency scheduling, optimization, new signatures, or
general-purpose language completeness.
