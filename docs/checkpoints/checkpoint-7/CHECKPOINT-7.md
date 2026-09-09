# Checkpoint 7: parameterized sequence concepts

Status: COMPLETE within this checkpoint. Parameterized concepts compose through
ordinary source definitions; this is not a claim of general-purpose completeness.

## Accepted descriptions

All four approved specimens are accepted verbatim; no wording revisions.

Collection (`collection.txt`):

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold.

Public application (`application.txt`):

> Determine whether the candidate belongs to the values above the threshold in the input sequence by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value.

Nested application (`nested.txt`):

> Determine whether the candidate belongs to the values above the threshold in a copy of the input sequence by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value.

Parameter-forwarding wrapper (`wrapper.txt`):

> Collect the values above the threshold in the input values in encounter order into a fresh sequence. Retain every occurrence.

Shared public context declares candidate and threshold as signed int64 inputs and
input as a read-only sequence of signed int64 values. Public results are boolean.
The collection and wrapper signatures return sequence<int64>. Their sequence
formal identity is `items`, with read_only access; their scalar formal identity
is `limit`, with value access. Definition formal reference forms are `the input`
for selection, `the input values` for the wrapper, and `the threshold` for both.
The standalone collection CLI context uses input/threshold runtime identities.

## Inspection and first check

Inspected the specification, grammar, vocabulary/profile frames, definition
signatures and instantiation, sequence resolution, collection production,
interpreter, and checkpoint handoffs. The initial worktree was clean. Baseline
`go test ./... -count=1` passed all four packages (stated-expr 0.458s, describe 0.844s,
engineering 1.679s, language 1.155s).

The one-participant restriction appeared in the sequence_concept frame, the
sequence parser/resolver's single source, and newDefinitionLibrary's explicit
one-sequence-formal check. Conditional production parsed only absence and always
put insertion on the false membership path.

The smallest coherent change adds one bounded scalar-plus-sequence relationship,
checks its named frame against existing definition signatures/bindings, and shares
conditional retention around either membership or integer comparison. The first
falsifiable check passed: approved collection source returns [7,8,7], compares
positions 0–4, and inserts only after the three true comparisons.

## Grammar, roles, and definition binding

The existing `sequence_concept/produce` construction remains a vocabulary phrase
followed by a recursive sequence expression. The new
`sequence_concept/parameterized_produce` construction is a vocabulary phrase,
an int64 context/formal reference supplying `parameter`, grammatical `in`, and a
recursive sequence expression supplying `source`. Its result role is
sequence<int64>. Only these two frames are admitted. Participant metadata order
is immaterial for sequence concepts; role names and types must match exactly,
without duplicates. Other historical frames retain their validation behavior.

Here `the values above` is the admitted vocabulary phrase. `the threshold` and
`the input sequence` are independent context references, not embedded term text.
`in` is grammar. The same sequence operand position accepts `a copy of` followed
by another sequence expression. No sentence template, parser callback, definition
identity branch, or selection algorithm is installed in the parser.

The vocabulary realization chooses ordinary definition `integer-selection` and
binds formal `limit` to grammatical role `parameter`, and formal `items` to role
`source`. The parser records participants by the construction's named roles;
resolution supplies typed references. The library checks result type, input-frame
arity, signature access/type compatibility, and complete unambiguous bindings.
Each concept input role must be bound exactly once. It then uses existing source
compilation, dependency checking, cloning, provenance, and identity freshening.
No production code recognizes `limit`, `items`, or `threshold` as formal names.

For the public source, `the threshold` resolves to input:threshold; the realization
binds limit to that reference. Ordinary instantiation replaces input:limit in the
resolved body and its nested bindings. In the wrapper, its own limit formal first
supplies the nested parameter role. Instantiating the wrapper substitutes the
caller's actual through that nested instance and comparison operand as well.
The scalar remains an immutable caller value throughout traversal.

Production's source position accepts a concept phrase without a redundant trailing
VALUES noun; that noun remains optional after sequence expressions to preserve
checkpoint 6 descriptions. Bare context production retains the existing VALUES
noun. Thus the wrapper needs no wording correction: its complete source expression
already denotes values, and its inner `the input values` is a declared formal
reference. This is a general source-position relationship, not a wrapper rule.

Visible-result rules are unchanged: only completed top-level outcome expressions
export results; nested operands do not separately export into enclosing discourse.
Outcome participants resolve left to right. Result phrases select their metadata
family intersected with visible declarations, requiring exactly one candidate.
Both distinct-values and values-above admit `those values`; a binary outcome with
both results followed by that phrase is a tested ambiguity. No nearest-reference
precedence is introduced. Anaphora reuses the existing result binder, adding no
producer evaluation. Competing input/concept/reference phrases still fail.

## Conditional retention and omitted commitments

Grammar `Retain each VALUE only when it` binds `it` to the traversal's current
occurrence value. The new vocabulary category integer_relation admits
`is greater than`, with left/right int64 and boolean result. Its right participant
is a declared scalar reference. The alternative absence construction retains its
destination reference and explicit lookup selection. Prefix collisions between
these two condition categories are rejected as metadata ambiguity.

Both condition forms share resolveProduction's create/traverse/return composition
and the conditionalRetention relationship: evaluate a boolean test, then execute
one insertion or an empty continuing activity according to its polarity. Strict
greater-than inserts on true. Absence uses the existing source-defined membership
result and inserts on false. Unconditional retention still inserts directly.

| Commitment omitted or abbreviated in source | Declared authority |
|---|---|
| Empty private result allocated before visits | Fresh production/accumulation contracts; ordered create_store before traverse. |
| Exhaustive occurrence traversal, including duplicates | Production contract and traversal semantics; explicit encounter order selects increasing positions. Empty traversal does no body work. |
| Strict signed comparison; equal values excluded | integer_relation/greater_than contract: exact signed int64, no subtraction or conversion. |
| One append on qualification, no append otherwise | Retention relationship plus sequence policy append_all_occurrences. Empty branch continues. |
| Finish comparison and selected insertion before advancement | Traversal and synchronous_before_advance accumulation conventions. |
| Return completed sequence, even empty | Production contract and return_value after exhaustive traversal. |
| Independent returned ownership and cleanup | Existing copy_on_return and private_until_scope_returns contracts; no ownership machinery changed. |
| Read-only stable input and threshold | Input-preservation profile and ordinary read_only/value signature access. |
| Complete producers once before consumers | Existing bind_result relationship and complete_before_next sequencing. |
| Boolean true/false and stopping | Existing witness contract: true on first final matching value, false after exhaustion; stop targets that search activation. |
| Finite work/resources | Existing required step budget and resource profile; errors expose no successful result. |

The sole new runtime behavior is sealed `greater_than`, sharing scalar reads,
preflight, budget charging, and comparison trace shape with equality. It uses Go's
signed int64 `>` and emits an actual greater_than event with operand references,
positions, source activations, result, and operation activation. It performs no
traversal, construction, insertion, or stopping. Those are separate existing nodes
composed from collection source. Physical storage remains foundational Go slices;
physical/backend realization has not been defined compositionally.

## Observed results and CLI trace

Input [4,7,4,8,7], threshold 4 unless stated. Seven actual `go run` commands
exited 0, each with tracing enabled:

| Source / inputs | Result | Steps | Final equality values |
|---|---|---:|---|
| collection / collection.inputs | [7,8,7] | 27 | none |
| application / absent (candidate 99) | false | 41 | [7,8,7] |
| application / present (candidate 7) | true | 36 | [7] |
| nested / absent | false | 62 | [7,8,7] |
| nested / present | true | 57 | [7] |
| application / empty | false | 9 | [] |
| nested / empty | false | 15 | [] |

The collection trace compares positions 0,1,2,3,4 at steps 6,10,14,18,22, producing
false,true,false,true,true. Insertions of 7,8,7 occur at steps 11,19,23. Completion,
return copying, and cleanup finish at step 27. Tests additionally execute thresholds
7 and 8 and obtain [8] and [], respectively.

Application selection instance1 completes and binds at step 29 (returned source
activation 21); final search starts at step 30. Its equality events at steps
35,38,41 read 7,8,7 from that returned source, against candidate 99.

Nested trace: copy instance1 enters at step 2/activation 2 and returns all five
values at step 21. result2 binds its returned source, activation 11. Selection
instance3 enters at step 23/activation 13; greater_than reads that same copied
source activation at all five positions. It completes/binds result4 at step 50,
returned source activation 32. Final search starts at step 51/activation 33 and
compares 7,8,7 at steps 56,59,62 using occurrence5 and returned activation 32.
Candidate 7 still completes both producers before its single final comparison.
Empty inputs complete every declared producer with zero-length results.

Actual command family, executed individually by a local subprocess loop:

```sh
go run ./cmd/describe -vocabulary checkpoint-7/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-7/collection.context.json -source checkpoint-7/collection.txt -execute -inputs checkpoint-7/collection.inputs.json -trace
for SOURCE in application nested; do
  for INPUT in absent present empty; do
    go run ./cmd/describe -vocabulary checkpoint-7/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-7/context.json -source "checkpoint-7/$SOURCE.txt" -execute -inputs "checkpoint-7/$INPUT.json" -trace
  done
done
```

## Decisive source-composition evidence

The wrapper body is compiled directly with public Compile under its declared
reference forms, returning [7,8,7]. A test-only vocabulary term then realizes the
wrapper through ordinary definition metadata. A reachable binary outcome contains
two wrapper instances supplied with different threshold inputs. This is a binding
probe: its declared shared-value outcome differs from its candidate-membership
strategy, so its overall result does not establish outcome conformance. Their
wrapper and nested selection bindings are respectively input:low/input:low and
input:high/input:high. Trace operands read five 4s and five 7s; each wrapper and
its nested selection insert exactly [7,8,7] or [8], and returns have lengths
3,3,1,1. Resolved instance IDs and runtime activations remain distinct.

Renaming both definitions' formal identities and updating realization bindings
preserves those results. Separate tests rename context IDs and reference phrases,
rename the selection definition identity, and reorder signature participants,
realization bindings, and concept-frame metadata without changing execution.

Replacing only selection's source body with unconditional collection, retaining
its signature (including unused scalar) and concept reference, changes the absent
application's final comparisons to [4,7,4,8,7], with no greater_than events. This
establishes source-derived execution, not conformance of the replacement body to
the selection contract. Body/property conformance remains trusted.

## Verification and boundary

Tests check all required results, complete producer execution and cleanup before
consumption, actual comparison identities and source activations, ordering and
insert polarity, empty input, equal-value exclusion, min/max int64, repeatability,
tracing independence, input preservation, and independent returned storage. Forty
small cases use seed 20260907 with expected results computed directly from input
values and thresholds, independently of compiler output.

Rejection tests cover missing/wrongly typed scalar and sequence phrases, missing,
duplicate, unknown and wrongly typed realization bindings, invalid frames,
condition phrase collisions, unresolved and reachable ambiguous result references,
trailing source, and an incorrectly typed retention operand. Existing definition
cycle and historical ambiguity tests still pass. Budget exhaustion during selection
in both applications prevents final search, exposes neither result alternative,
and releases created stores; subsequent execution is unchanged. Deferred membership
inside a substituted selection body fails preflight on empty input with zero steps
and no trace or successful result.

CLI tests cover collection and boolean wire results, traced/untraced execution,
comparison/source activation separation, composition inspection, and budget errors
with empty stdout. Existing CLI implementation and flags are unchanged.

Final verification after code/test edits, all exit 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.453s
ok  github.com/stated-lang/stated/cmd/describe  0.724s
ok  github.com/stated-lang/stated/engineering  0.950s
ok  github.com/stated-lang/stated/language     1.292s

go vet ./...
(no diagnostics)
```

A development wrapper test initially used a result phrase that was a prefix of its
test-only concept phrase. Existing ambiguity rejection correctly rejected it; the
test-only result phrase was changed to `that forwarded sequence`. None of the four
approved specimens changed. No known verification failures remain.

Changed production files: engineering/metadata.go, definitions.go, sequences.go,
lex.go, resolve.go, execute.go. Added engineering/parameters_test.go and
cmd/describe/parameters_test.go. Added checkpoint-7 vocabulary, four source files,
two contexts, four input files, and this handoff. All historical documents, source
specimens, profiles, tests, and unrelated files are preserved. No dependencies,
network, Git identity changes, or remote configuration were needed.

Scalar arguments remain declared int64 references only. No literals, arithmetic
expressions, optional parameters, coercions, general predicates, higher-order
functions, hashing, sorting, operational recursion, optimization, Go backend, or
broad type-system redesign. The algorithm remains source-defined through reusable
collection and conditional-control relationships. Work and verification completed
within 15 active minutes, without interruption, inside the 60-minute bound. Diff
review and local commit conclude this checkpoint; no next checkpoint is started.
