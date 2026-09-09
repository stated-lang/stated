# Implemented language and semantics

For source-declared named projects through the public `stated` CLI, see the
[named-function guide](../../docs/NAMED-FUNCTIONS.md). The context-based
`describe` workflow and single-composition backend below remain separate.

This reference describes the engineering controlled-English implementation used
by the PoC v0.1 release candidate. It is deliberately bounded. A phrase is
available only when both the fixed grammar admits its category at that position
and the maintained vocabulary declares one unambiguous matching term with a
compatible role frame.

Source is case-insensitive ASCII prose. Words may contain internal hyphens.
Whitespace is insignificant; `.`, `,`, `;`, and `'` are tokens. Other
characters, bare decimal literals, parentheses, comments, and quoted names are
not part of this language. Fixed punctuation in the templates below is
required.

## Contexts and types

Self-declaring project documents may coordinate runtime declarations before
the computation boundary:

```text
The program accepts an integer sequence named input, an integer named lower, and another integer named upper.
The program computes the following result.
COMPUTATION
```

Every item retains an explicit type and name. `and` makes every item mandatory
and preserves authored binding order; declaration `or` is rejected because
alternative input sets are unsupported. Comma lists require a final `and`,
with an optional Oxford comma. `another` is valid only on a noninitial item
whose explicit type appeared earlier in that same list. It declares a fresh
name: it neither copies a value, requires unequal values, nor crosses a
sentence. Initial `another`, omitted types, and duplicate names are errors.

A source file has a separate context JSON object:

```json
{
  "inputs": [
    {"id":"input","forms":["the input"],"type":"sequence<int64>"},
    {"id":"threshold","forms":["the threshold"],"type":"int64"}
  ]
}
```

`id` is the runtime JSON key. Each nonempty `forms` entry is an author-visible
reference phrase. Supported input types are `int64`, `pair<int64,int64>`,
`sequence<int64>`, and `sequence<sequence<int64>>`. Runtime pairs are JSON
arrays of exactly two integers. Sequences are JSON arrays; nested sequences are
arrays of integer arrays. Missing and unknown keys, nulls, fractions,
out-of-range integers, malformed shapes, duplicate JSON keys, and trailing JSON
are errors. Inputs are stable and read-only.

Optional context `groups` have `form` and `inputs` fields and group existing
input IDs where a grammar position explicitly admits a group. They do not
create values or types. The release examples need no groups.

## Vocabulary concepts, roles, and realization

Every vocabulary term has a stable `id`, `canonical` phrase, one or more alias
`forms`, a grammatical `category`, a sealed `operation`, typed semantic
`participants`, and a descriptive `definition`. The grammar chooses by category
and phrase; it never gives executable meaning to a familiar English name.

`sequence_concept` and `integer_concept` terms can have a `realization` of kind
`composed`. Its `definition` names an ordinary definition envelope and its
bindings map semantic participant roles such as `source`, `parameter`, `state`,
and `result` to that definition's formal IDs. Mapping is by role, not declaration
order or phrase spelling. Lookup policy can similarly select a composed
definition. A `deferred` realization remains accepted metadata but is not
executable.

The library's `definitions` array declares ordinary source bodies:

```json
{
  "id": "integer-double",
  "participants": [
    {"id":"input","forms":["the input value"],"type":"int64","access":"read_only"}
  ],
  "result": "int64",
  "body_file": "definitions/integer-double.txt"
}
```

Body paths are relative to `vocabulary.json`. All bodies are loaded and compiled
before the public description, including unused definitions. Definition
dependency cycles, missing bodies, bad bindings, result mismatches, and invalid
access are rejected. Each invocation gets fresh local binders, accumulators,
sequences, worklists, and control targets. A body can read its formal inputs but
cannot mutate a caller sequence. Contract prose in vocabulary metadata is
trusted documentation; source bodies, type frames, bindings, and executable
operations are mechanically checked.

## References, scope, aliases, and ambiguity

References can denote context inputs, visible prepared results, a current
occurrence (`that value` in its fixed scope), an accumulated state, or a
construction/tabulation-owned sequence in its fixed scope. Prepared values are
visible only after their declaration and within the containing computation.
Occurrence, accumulated-state, completed-table, discovered-values, and result
sequence references do not escape their owning construct.

Resolution is declaration-based and signature-blind until a unique phrase is
chosen. All matching declarations at the current grammar position compete:
input forms, prepared result forms, scoped declarations, vocabulary concepts,
and special row/construction forms where applicable. Zero matches and multiple
matches are errors. Type checking happens afterward and never breaks a tie.

Multiple overlapping aliases of the *same* vocabulary declaration count as one
candidate in their stored form order. Distinct integer-concept declarations may
overlap and are rejected as ambiguous at use; longest match and vocabulary order
do not select a winner. Most same-category overlaps and several shared grammar
families are rejected when metadata is loaded. Context/vocabulary or
prepared/context collisions remain use-site ambiguities and report candidates.

## Preparation versus evaluation at use

Preparation is explicit and ordered:

```text
First compute EXPRESSION. Then compute EXPRESSION. Then COMPUTATION
```

The first keyword must be `First compute`; later declarations use `Then
compute`; after the final period, `Then` introduces the computation. Each
prepared expression runs once, completely, before the next preparation or main
computation. Its vocabulary-declared result phrase (for example `that copy`) or
the generic scalar phrase `that computed value` reuses the stored result.

Without preparation, a vocabulary concept embedded at a use site is evaluated
for that use. Repeated textual uses are independent; there is no implicit
caching or common-subexpression sharing. A computed sequence that must serve a
grammar position requiring an existing sequence must be prepared first.

Preparations admit scalar expressions, constructed sequences, and compatible
integer/sequence concepts. Pair results cannot be prepared. `an empty sequence`
and `the sequence consisting of ...` preparations publish only `that constructed
sequence`.

## Scalar and sequence expressions

The bounded scalar grammar contains:

```text
one
VISIBLE-INT64-REFERENCE
that value                         # only in a current-occurrence scope
the accumulated value             # only in an accumulation/repetition scope
INTEGER-CONCEPT SCALAR
PARAMETERIZED-INTEGER-CONCEPT SCALAR in SEQUENCE
the length of SEQUENCE
the value at position SCALAR in SEQUENCE
the pair consisting of SCALAR and SCALAR
the first component of SCALAR
the second component of SCALAR
the sum of SCALAR and SCALAR using checked addition
the difference of SCALAR and SCALAR using checked subtraction
the quotient of SCALAR and SCALAR using checked division
```

There is no zero literal: release bodies form zero as checked `one - one`.
Arithmetic is signed `int64`; addition and subtraction overflow, division by
zero, and `MinInt64 / -1` fail. Division truncates toward zero. Indexed reads
evaluate the position once, then require `0 <= position < length`. Length is
checked for representability as `int64`.

Sequence expressions contain existing input/prepared/scoped sequence references,
compatible sequence concepts, a nested row selection (`the sequence at position
SCALAR in NESTED-SEQUENCE`), `an empty sequence`, and:

```text
the sequence consisting of SCALAR [followed by SCALAR]... values
```

Elements evaluate and append left to right. A failure publishes no sequence.
Concept-specific source and parameter placement follows its participant frame;
the vocabulary phrase alone does not make every combination legal.

## Traversal, collection, and aggregation

For an existing context reference whose phrase does not include the occurrence
noun, the main collection shape is:

```text
Collect SEQUENCE-REFERENCE values [in encounter order] into a fresh sequence.
Retain every occurrence.
```

For example, a context form `the input` composes as `Collect the input values
...`; `values` is the vocabulary-selected occurrence noun, not part of that
context reference. The fixed noun remains required after every ordinary
context reference, including a form ending in `sequence`: `Collect the
reference sequence values ...`. A vocabulary-selected sequence concept supplies its own
complete phrase, as in `Collect the distinct values of the reference sequence
in encounter order into a fresh sequence.`. Prepared result phrases such as
`those values` are likewise complete sequence phrases where the grammar admits
them. Retention may instead be conditional (`Retain each value only when
CONDITION.`), and may add:

```text
Replace each retained value with SCALAR before appending it.
```

Traversal is increasing position and stable. The current occurrence is bound
once. Boolean coordination uses these bounded forms:

```text
PREDICATE and it PREDICATE
PREDICATE, it PREDICATE and it PREDICATE
PREDICATE, it PREDICATE, and it PREDICATE
```

The same forms may end in `or`. `and` stops at the first false child; inclusive
`or` stops at the first true child. Reached children run in authored order, and
a reached error stops evaluation. Skipped children neither execute nor incur
semantic step charges, but every child is parsed, resolved, type-checked, and
inspected by the Go backend. Coordination wrappers and punctuation add no
semantic charge, so equivalent comma and non-comma spellings have equal step
budgets. Bare comma lists are rejected. Mixed `and`/`or` lists are rejected
with a grouping diagnostic because this round has no Boolean grouping syntax
and assigns neither connector precedence.

Rejected occurrences skip their update and transformation. Fresh destinations
are private, accept appends synchronously, and are copied at return. Membership
against `the collected sequence` observes the actual transformed destination
accumulated so far, not a hidden set of original inputs.

Aggregations use a vocabulary aggregation phrase followed by a sequence, for
example:

```text
Sum the input values in encounter order. Include every occurrence.
Count the input values in encounter order. Include each value only when CONDITION.
```

The vocabulary manifest fixes zero initialization, contribution (`one` or the
current value), and checked addition. Empty traversal returns zero.

Membership/search descriptions traverse a sequence in encounter order, compare
exact integers, and stop the targeted search at the first match. Stable distinct
collection uses the source-defined linear membership body against the already
collected prefix. The maintained set policy is deliberately deferred; do not
author a release program that requires it.

## Conditional computations

The fixed outer form admits the same coordination over complete comparisons:

```text
If COMPARISON [and|or COMPARISON]..., COMPUTATION Otherwise, COMPUTATION
```

Exactly one branch executes after the test. Both branches are nevertheless
parsed, resolved, type-checked, and inspected by the Go backend. Their result
types must match. Directly nesting another conditional computation is not
supported, although branch bodies can contain their own ordered activities and
source-defined calls.

Shared coordination applies to project input declarations, retention/inclusion
Boolean conditions, and the complete scalar comparisons in an outer `If`.
A connector inside a vocabulary phrase or nested scalar expression remains
owned by that item grammar. Fixed `and` inside pair construction and checked
arithmetic retains its construct-specific meaning. Construct-owned search,
worklist, accumulation-stop, and repetition-guard relationships remain their
existing single-test control grammar rather than becoming general enumeration
sites. Output lists, records, unions, effect or statement sequencing, and forms
such as `perform A and B` are not introduced.

## Sequential accumulation and repetition

Sequential accumulation traverses an authored source in encounter order from an
initial `int64` or pair state. A vocabulary-selected ordinary transition receives
the current occurrence and state and returns the next state. Updates are atomic:
the old state remains current until the source-defined call succeeds and its
result is bound. Optional prefix publication appends each completed state or a
supported observation; optional stopping uses an exact, targeted boundary and
does not escape an enclosing traversal or definition.

State-driven repetition has the release-example shape:

```text
Iterate from INITIAL using TRANSITION in SEQUENCE for PARAMETER.
Before each update, continue only when SCALAR INTEGER-RELATION SCALAR.
Return the first component of the accumulated value.
```

The transition's declared frame controls whether `in SEQUENCE` and `for
PARAMETER` are required. Exactly one control policy is required: either a
pre-update guard (`Before each update, continue only when ...`) or the supported
post-update stop form. State and transition result types must be identical.
Returning the whole final state, a supported scalar observation, or an authored
prefix sequence depends on the fixed terminal clause. The lower-bound example
is the maintained pair-state specimen; component features do not imply arbitrary
state types or control combinations.

## Worklists

The complete fixed form is represented by examples 06–08. It selects either
`first-in, first-out` or `last-in, first-out`, optionally includes the entire
admission/recording clause, always appends each removed item to a fresh result,
optionally stops on exact equality, invokes exactly one parameterized sequence
concept for expansion, and continues until empty.

FIFO uses append plus a head index. LIFO uses append plus tail removal. With the
admission clause, discovery happens at admission time using source-defined
linear membership; accepted values are recorded before enqueue. Expansion
neighbors retain encounter order. The target test happens after result append
and before expansion, so a matched vertex's row is not read. Worklist,
discovered, and result storage is fresh per activation.

The opening clause composes as follows:

```text
Process SEQUENCE-REFERENCE values using a first-in, first-out worklist.
Process COMPLETE-VALUE-SEQUENCE-PHRASE using a first-in, first-out worklist.
```

Thus a context reference `the seed` uses `Process the seed values ...`, while a
context form ending in `sequence` uses `Process the seed sequence values ...`,
and a prepared result `those values` uses the natural `Process those values ...`.
The former release wording `Process those values values ...` remains accepted
as a bounded legacy spelling; new descriptions should use the natural form.

LIFO admission-time discovery establishes the documented pending order only. It
does not claim recursive DFS entry/exit semantics.

## Tabulation

The fixed form is:

```text
Build a table from SEEDS values in encounter order.
Until its length reaches LENGTH length, extend it using RECURRENCE [over SEQUENCE].
Return the completed table.
```

The final clause may instead return a supported scalar observation of `the
completed table`. Seeds are copied left to right into a fresh private table.
Before every attempted extension, stored length is compared with the requested
length. A compatible ordinary recurrence receives the next position, read-only
completed table, and—only for the external frame—the authored external sequence.
Its returned `int64` is appended atomically. The completed table is copied on
return; a scalar final observation is copied by value.

The Fibonacci and nonadjacent examples are supported combinations. There is no
generic recurrence protocol, shrinking table, writable table formal, or
arbitrary element type.

## Returns, ownership, and failure boundaries

Public descriptions return through their computation shape. A leading `Return
SCALAR.` is admitted only inside an ordinary definition body. Sequence returns
copy elements into a caller-owned result. Scalars and pairs copy by value.
Input sequences, prepared results, definition formals, and nested rows remain
read-only. A failure returns no partial public result and releases private state.

Interpreter and generated programs charge the same semantic nodes and stop
before a step that would exceed the positive budget. The default is 100000.
Arithmetic overflow, division by zero, bounds, malformed runtime input, and
budget exhaustion are explicit diagnostics. Whole-tree interpreter/backend
preflight means unsupported or deferred work is rejected even beneath a runtime
branch that would not be selected; runtime failures inside an unselected branch
are skipped.

Unsupported operations include arbitrary literals, strings, floating point,
maps, generic tuples or generics, recursion/cycles, effects, mutation of input,
sorting, hashing execution, parallelism, tracing in generated code, and any
syntax or role combination not described above. See `SUPPORT.md` for the four
separate support boundaries.
