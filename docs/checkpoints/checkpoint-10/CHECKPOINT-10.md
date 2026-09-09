# Checkpoint 10: integer expressions evaluated at their point of use

Status: COMPLETE for source-defined integer comparison operands with local
execution placement. This does not establish a complete expression language.

## Accepted descriptions

All three approved specimens are accepted verbatim, with no wording revisions.

`count.txt`:

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the number of values in the reference sequence.

`sum.txt`:

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold and it is greater than the sum of values in the reference sequence.

`nested.txt`:

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the number of values in the distinct values of the reference sequence.

Input and reference are read-only signed-int64 sequences. The sum specimen also
declares an int64 threshold. Collection ordering, preservation of retained
occurrences, independent return storage, and copy-on-return remain unchanged.

## Inspection and placement problem

Inspected sequence-expression parsing, participant resolution, pending bindings,
shared conditions, definition signatures/instantiation, and runtime result binding.
Initial worktree was clean. Baseline tests passed:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.342s
ok  github.com/stated-lang/stated/cmd/describe  1.148s
ok  github.com/stated-lang/stated/engineering  1.582s
ok  github.com/stated-lang/stated/language     0.686s
```

Existing participant resolution appends sequence producers to sequenceBindings.
Outcome bindings wrap the complete check; collection-source bindings wrap the
value-producing scope; activity bindings wrap that activity. This deliberately
finishes those producers before their consumers. Blindly adding computed condition
operands to that list would run them before traversal, share results across
occurrences, and evaluate them despite an earlier failed condition or empty input.

The smallest extension adds an integer-concept parsing category and lowers each
computed comparison operand into its own producer/result-binding/comparison tree.
The entire tree remains a condition child. Existing bind_result already supports
an integer producer and boolean consumer, so no runtime change was needed.

## Grammar and ordinary definition binding

Only the integer comparison operand in retention/inclusion conditions gains this
syntax: either one declared int64 input/formal reference, or an admitted
integer-concept phrase followed by an existing recursive sequence expression.
Other scalar positions remain reference-only. No literals, arithmetic expression
syntax, scalar anaphora, or explicit public binding is introduced.

| Admitted phrase | Typed frame | Ordinary realization |
|---|---|---|
| the number of values in | source: sequence<int64>, result: int64 | integer-count, existing checkpoint-9/count.txt |
| the sum of values in | source: sequence<int64>, result: int64 | integer-sum, existing checkpoint-9/sum.txt |

The bounded category is integer_concept/produce. Metadata supplies phrases,
participants, and the existing realization envelope; formal items binds to
semantic role source. Definition identity never comes from phrase spelling in Go.
The sequence operand may be a context reference or a composed sequence concept,
such as distinct values. No new scalar-definition registry or instantiator exists.

Integer parsing collects all admitted context and integer-concept phrase matches
before requiring exactly one. Types do not select a winner: a competing boolean
context phrase still makes the expression ambiguous. Type checking follows phrase
resolution. Missing/unknown references and trailing syntax remain local errors.
Result reference forms are not admitted for integer concepts.

The ordinary library now validates both sequence and integer concepts against the
result role of their declared frame. It checks exact signature result, input arity,
read_only sequence access, and complete typed realization bindings through its
existing binder. It still compiles all source bodies, checks dependency cycles,
and freshens all local identities and references through the existing visitor.

## Explicit evaluation convention and lowering

A computed operand executes every time runtime reaches that operand. In a
retention/inclusion decision:

1. The existing outer traversal binds the current occurrence.
2. Earlier conjunction children execute in source order and may stop on false.
3. If this comparison child is reached, its nested sequence producers complete,
   then its integer definition completes.
4. A fresh runtime binding receives that integer, then the comparison reads it.
5. Further conditions or the single guarded activity proceed normally.

No invariant-expression lifting, cross-occurrence cache, implicit result sharing,
repeated-expression elimination, or source-order changes occur. Empty traversal
never enters these local producers. Two identical textual expressions are distinct
static uses, each executed independently when reached.

For an ordinary scalar reference, lowering remains a plain comparison. For an
integer concept, conditionComparison temporarily isolates pending sequence bindings
while resolving that concept's source. It instantiates the integer definition and
wraps the comparison with an int64 bind_result. Any nested sequence bindings wrap
that local comparison tree in dependency order. A deferred restoration restores
the outer pending list on both success and error; the shared identity counter
continues to supply fresh identities.

The result is inserted as one child of the existing ordered and node, beneath
outer traversal. Count-of-distinct therefore constructs distinct values, counts
them, and compares anew for each reached occurrence. The integer binding does not
escape the comparison, and nested sequence results do not gain discourse visibility.

Existing outcome/source-level sequence placement is unchanged. A test counts a
copy of the input with a condition using count-of-distinct reference values: the
outer copy completes once, while the inner distinct and count definitions each
execute four times. This verifies preservation of pending outer bindings as well
as isolation of local ones. Inclusion and retention use the same condition resolver.

No executable node, arithmetic operation, evaluator branch, runtime trace event,
or foundational operation was added. Source/use provenance is carried by ordinary
origins, references, and binders; generic instantiation reaches all these existing
nodes. The new code changes only parsing, metadata/signature validation, and lowering.

## Actual execution evidence

The three specimens and three overflow-boundary CLI commands ran with tracing.
All successful runs exited 0; reached overflow exited 1 with empty stdout.

| Case | Result | Integer activations | Distinct activations | Steps |
|---|---|---:|---:|---:|
| Count: input [1,3,4,5], reference [9,9,2] | [4,5] | 4, each returns 3 | 0 | 82 |
| Count-of-distinct, same inputs | [3,4,5] | 4, each returns 2 | 4 | 239 |
| Guarded sum: input [1,4,7], threshold 4, reference [2,3] | [7] | 1, returns 5 | 0 | 33 |
| Skipped overflow: input [1,4], threshold 4, reference [MaxInt64,1] | [] | 0 | 0 | 14 |
| Empty input, same overflowing reference | [] | 0 | 0 | 4 |
| Reached overflow: input [1,7], threshold 4, same reference | execution_overflow | one attempted sum | 0 | no successful result |

Count definition activations 6,21,36,51 return 3 at steps 20,39,58,77. Their
comparisons immediately follow at steps 21,40,59,78, using distinct returned scalar
source activations 8,23,38,53. Results are false,false,true,true for values 1,3,4,5.
Each producer initializes a fresh zero accumulator, traverses reference positions
0,1,2, and updates by one three times before its own comparison.

For nested count, distinct activations 6,54,102,150 return length two at steps
47,105,163,221. Tests assert their actual collected values [9,2], and that each
count traverses that visit's returned source activation. Count returns 2 at steps
59,117,175,233; comparisons follow at 60,118,176,234. No returned sequence or
accumulator activation is reused across visits.

For guarded sum, initial comparisons 1>4 and 4>4 fail at steps 7 and 12. Only 7>4
succeeds at step 17. Sum activation 16 returns 5 at step 29; the comparison 7>5 at
step 30 reads its returned scalar source activation 18. Only then is 7 inserted.

A separate public Compile test repeats the same count comparison twice on
[1,3,4,5]. The first comparisons for 1 and 3 fail, skipping the second use. Both
uses execute for 4 and 5: six count activations total, each with fresh accumulator
state, result binding, and its own comparison. Output remains [4,5]. Empty inputs
for every approved specimen return [] with no condition-local definition entries.

Expected actions are independently specified: outer visits, producer starts,
actual sequence insertions, accumulator initialization/updates, producer returns,
local integer binding, comparisons, and guarded insertion. Resolved binder and
instance identities classify events; runtime activations distinguish repeated
execution. Expectations do not come from parser output.

Actual CLI command family, executed individually with a local subprocess loop:

```sh
go run ./cmd/describe -source checkpoint-10/count.txt -vocabulary checkpoint-10/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-10/context.json -inputs checkpoint-10/inputs.json -execute -trace
go run ./cmd/describe -source checkpoint-10/nested.txt -vocabulary checkpoint-10/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-10/context.json -inputs checkpoint-10/inputs.json -execute -trace
go run ./cmd/describe -source checkpoint-10/sum.txt -vocabulary checkpoint-10/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-10/conditional.context.json -inputs checkpoint-10/sum.inputs.json -execute -trace
# The same sum command was also run with each of these input files:
# skipped-overflow.json, reached-overflow.json, empty-overflow.json
```

CLI tests also run traced/untraced variants, verify invocation counts and identical
step costs, inspect local bind_result nodes, and require empty stdout on overflow.

## Source bodies and nested definitions

Changing only integer-count's source from unconditional count to unconditional sum,
retaining its identity, signature, concept reference, and caller, makes all four
operands return 20 and the application return []. Runtime contributions change
from 1,1,1 to 9,9,2, and resolved contributions change from integer_literal to
integer_value. Every comparison reads its corresponding returned 20. This proves
source-derived execution, not conformance to the concept's counting contract.

Another test renames the integer definition identity and formal, updates metadata
bindings, renames the admitted concept phrase, and renames context phrases/IDs.
Results and point-of-use activations remain correct without production-code changes.

A registered ordinary collection definition contains the computed-count condition
and receives both sequences through read_only formals. An explicitly internal
caller instantiates it twice through the existing library. Tests check distinct
nested result binders, scopes and accumulator identities; substituted caller
references input:actual and input:comparison; qualified body/use provenance; four
fresh count activations per outer evaluation; and repeat execution independence.
Both invocations return [4,5]. No new public signature construction was needed.

## Failures, compatibility, and verification

An overflowing sum behind an earlier false comparison is not evaluated, including
on empty traversal. When reached for 7, it returns execution_overflow, inserts
nothing for the failing occurrence, and publishes neither boolean, integer nor
sequence result. All created collection/accumulator stores are released. Runtime
arithmetic overflow remains distinct from preflight validation.

Budget failure inside a reached operand prevents result binding and insertion,
exposes no successful result, and releases all created storage. A subsequent
execution matches the prior successful trace. Deferred lookup inside a later
count-of-distinct operand is rejected with execution_deferred before any action,
even when the earlier comparison would fail. An unsupported child in a similarly
skipped sum producer is also rejected before execution. Both yield zero steps and
empty trace; short-circuiting does not exempt children from preflight.

Local rejection tests cover unknown integer concepts, missing sequence operands,
scalar-as-sequence operands, unsupported following arithmetic, trailing text, and
ambiguous phrases despite incompatible types. They assert exact local diagnostic
spans. Metadata/signature tests reject boolean or sequence result definitions,
invalid/missing/duplicate bindings, and missing source realizations. Ordinary
dependency-cycle rejection remains tested. Other scalar positions deliberately
reject computed operands rather than expanding the public scope.

Input and reference preservation, independent returned storage, repeated traces,
tracing independence, and existing sequence-producer placement are verified.
Historical boolean, sequence, integer, exact-int64, ownership, budget and CLI suites
all pass; the interpreter and result API are unchanged.

Final verification after all code/test edits, exit 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.335s
ok  github.com/stated-lang/stated/cmd/describe  0.341s
ok  github.com/stated-lang/stated/engineering  1.011s
ok  github.com/stated-lang/stated/language     0.272s

go vet ./...
(no diagnostics)
```

No known failures remain. Diff review found no phrase/definition identity dispatch,
count/sum-specific evaluator, algorithm shortcuts, or global binding-placement
change. git diff --check passed.

Changed existing files: engineering/lex.go, metadata.go, definitions.go, resolve.go.
Added engineering/integers.go, engineering/integers_test.go,
cmd/describe/integers_test.go, checkpoint-10 vocabulary, three specimens, two
contexts, five input files, and this handoff. Historical files and source bodies
are preserved; the new manifest references them. No dependencies, network, Git
identity changes, or remote configuration were needed.

No new algorithm/arithmetic operation, optimization, caching, general expression
language, scalar anaphora, public result sharing, signature proliferation, or
backend. Work and verification completed within 20 active minutes without
interruption, within the 60-minute limit. Diff review and local commit end this
checkpoint; no further expansion is started.
