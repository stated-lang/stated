# Checkpoint 9: scalar accumulation and integer-valued definitions

Status: COMPLETE for bounded scalar accumulation and ordinary integer-result
composition. This is not a general reduction language or arbitrary mutable-state API.

## Accepted descriptions

All approved wording is accepted unchanged, including unconditional summation.

`count.txt`:

> Count the input values in encounter order. Include every occurrence.

`conditional-count.txt`:

> Count the input values in encounter order. Include each value only when it is greater than the threshold.

`conditional-sum.txt`:

> Sum the input values in encounter order. Include each value only when it is greater than the threshold.

`sum.txt`:

> Sum the input values in encounter order. Include every occurrence.

Shared assumptions: source is a read-only sequence of signed int64 values. A signed
int64 threshold is declared where used. Results are int64; duplicate occurrences
remain separate. No wording corrections were necessary.

## Inspection and initial check

Inspected parsing, collection/condition resolution, signatures and instantiation,
result binding, interpreter, execution contracts, and existing integration tests.
The worktree was initially clean. Pre-edit baseline passed:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.447s
ok  github.com/stated-lang/stated/cmd/describe  0.864s
ok  github.com/stated-lang/stated/engineering  1.645s
ok  github.com/stated-lang/stated/language     1.105s
```

The restrictions were explicit: definitions admitted boolean/sequence results;
value_scope and bind_result handled sequence results only; runtime private state
was sequence storage; conditions were shared but their inclusion clause lived in
the collection parser. There was no integer-valued contribution or checked update.

The smallest extension shares inclusion parsing and condition resolution, adds a
bounded accumulation frame and contribution policy, generalizes value scopes and
result binding to int64, and introduces explicit scalar state/update/return nodes.
First falsifiable check passed: the four results are 5,3,22,30 with the exact
per-occurrence condition and update actions specified independently in tests.

## Shared grammar and declared choices

Both verbs belong to the same aggregation/accumulate_scalar category with source
sequence<int64> and result int64 participants. An admitted aggregation phrase is
followed by a sequence expression, VALUES noun (optional after an existing sequence
expression), existing order modifier, period, inclusion term, and inclusion clause.
The aggregation parser never branches on count versus sum.

The inclusion clause is extracted from collection retention and reused directly:
`every OCCURRENCE`, or `each VALUE only when it` followed by the existing repeated
atomic-condition relationship. Greater-than and ordered conjunction use the same
parser and resolver as collections, including `and it` / `, and it` separators,
short-circuit behavior, and scalar-reference type checks. Collection retention
calls this same inclusion parser. No second condition implementation was added.

Both atoms and contribution receive the same resolved current-occurrence binder.
An aggregation supplies no collected destination. Absence therefore produces a
local scope diagnostic at `the collected sequence`, even when a preceding condition
could skip it at runtime. No hidden collection is allocated. Existing collection
absence behavior and tests remain intact.

Vocabulary metadata supplies only these bounded foundational choices:

| Term | Initial | Contribution | Update |
|---|---|---|---|
| count | zero | one | checked_int64_add |
| sum | zero | current_value | checked_int64_add |

The manifest contains no operational graphs. Unsupported initialization,
contribution, update, or participant frames fail validation. These contribution
expressions are foundational metadata choices; they were not authored in
controlled English. A test changes count's contribution metadata to current_value
and observes 11 for [4,7], proving that spelling does not select an evaluator loop.
That altered metadata is not claimed to conform to a counting contract.

The aggregation vocabulary contract fixes zero initialization, exhaustive traversal,
duplicate preservation, synchronous update, immediate checked overflow, and return
of the completed scalar. Explicit encounter order selects increasing positions;
the existing profile supplies the same default, stable read-only input, sequencing,
and resource assumptions. The inclusion contract fixes whether an occurrence
contributes. No insertion, deduplication, or early successful stopping is implied.

## Explicit representation and runtime contract

The resolved body is an int64 value_scope containing initialization, the existing
traverse node, and return_integer, in that order. Conditional traversal has an
existing branch whose true activity is the single scalar update. Unconditional
traversal contains the same update directly. Nothing in the scalar evaluator
traverses a sequence or dispatches on a definition identity or algorithm title.

| Node | Meaning |
|---|---|
| value_scope, int64/copy_value | Own private scalar storage; sequence its children; require an integer return; clean up on success or failure. Sequence scopes retain copy_on_return unchanged. |
| create_accumulator | Declare a fresh int64 Binder initialized to zero. Target identifies the owning value scope. |
| integer_literal | Foundational typed integer contribution; count's resolved child contains one. No source literal/update-expression grammar is exposed. |
| integer_value | Read its resolved int64 Source; summation supplies the current occurrence's value. |
| checked_add_store | Source references the private accumulator; one int64 child supplies contribution. Read, check, and store one sum. Left records the same occurrence for trace provenance. |
| return_integer | Read and return an int64 by value, preserving scalar-source provenance. |
| bind_result, int64 | Evaluate producer once, bind its returned integer immutably, then execute consumer. Sequence binding remains supported. |

Scalar storage is a private runtimeAccumulator owned by its value-scope activation,
with an ID, initialization activation, int64 value, and declaration provenance.
An update requires an accumulator cell; it cannot modify an ordinary input scalar
or bound integer result. Cleanup deletes owned accumulator cells and releases the
ownership list. Return copies the integer value before cleanup; downstream cells
hold that value and diagnostic provenance, not a mutable accumulator pointer.

Checked addition uses sign-specific bounds: for positive contribution b reject
prior > MaxInt64-b; for negative b reject prior < MinInt64-b. Those bound
subtractions are representable in their corresponding sign branches. Only after
checking is prior+b computed and stored. Overflow returns execution_overflow,
performs no failed update, stops traversal immediately, and publishes no result.
[MaxInt64,1,-1] fails on the second occurrence; later compensation is never visited.
No wider accumulator, reassociation, wrapping, saturation, or postponed check exists.

Allocation, scalar read, literal/current-value contributions, checked add-and-store,
and by-value return are foundational. Source descriptions select accumulation,
traversal order, and inclusion; the ordinary definitions supply executable bodies.
This is not a claim that physical storage or arithmetic has been constructed in
controlled English.

## Budget, traces, API, and definitions

Existing node-entry and occurrence-visit charging is preserved. Initialization is
one node-entry step; an update charges its entry plus its contribution child's
entry. Its read/check/store is one atomic state operation within that charged
update; there is no interruption after a checked result is computed but before
storage. Return is one node-entry step, independent of integer magnitude. Existing
sequence return-copy charges remain unchanged. Errors during child evaluation
prevent the update. Cleanup and traces consume no extra steps.

Actual events include accumulator_initialize (zero, owner and storage activation),
accumulator_update (prior, contribution, result, occurrence reference/position and
storage activation), integer_return, integer_complete, and accumulator_release.
Definition return and result_bind carry int64 type/value. Ordinary comparison and
visit events remain separate. No trace is synthesized from source or expectations.
Tracing does not change result or step cost; the existing aggregate trace bound is
preserved and tested for the examples.

Execution.Integer *int64 joins existing Result *bool and Collection *[]int64.
Exactly one is non-nil on success; all are nil on error. Integer JSON is
`{"result_type":"int64","result":0,"steps":4}` for empty count. Zero is present
as a number. JSON decoding/marshalling uses int64 directly, including extrema;
integers do not pass through float64. Boolean and sequence wire shapes are
unchanged. Existing CLI flags and implementation need no branch changes because
they already serialize the Execution result API.

All four bodies are registered in the existing definition envelope, with int64
results, a read_only sequence formal `items`, and value formal `limit` when used.
The normal compiler validates body/result type agreement and dependency cycles.
There is no new registry or scalar-concept noun phrase. Existing generic node
visitation reaches contribution children and scalar references, freshens Binder,
Target and scope identities, and qualifies body/use origins. Tests instantiate a
renamed sum definition with a renamed formal twice, checking distinct accumulator
identities, correct owners, provenance, and results.

## Observed CLI results

All successful commands below exited 0; overflow exited 1 with empty stdout and
an execution_overflow diagnostic on stderr. Input [4,7,4,8,7], threshold 4:

| Source | Result | Steps | Accumulator values after updates |
|---|---:|---:|---|
| count | 5 | 19 | 1,2,3,4,5 |
| conditional-count | 3 | 27 | 1,2,3 |
| conditional-sum | 22 | 27 | 7,15,22 |
| sum | 30 | 19 | 4,11,15,23,30 |
| count, empty input | 0 | 4 | none |
| sum, [MaxInt64] | 9223372036854775807 | 7 | MaxInt64 |
| sum, [MaxInt64,1,-1] | execution_overflow | no successful result | only first update succeeds |

Conditional-count and conditional-sum update positions 1,3,4 at steps 12,21,26.
Count's prior/contribution/result triples are (0,1,1), (1,1,2), (2,1,3). Sum's are
(0,7,7), (7,8,15), (15,7,22). Greater-than comparisons visit all five positions;
excluded occurrences have no updates. Both return at step 27 after full traversal.

Actual command family, executed individually using a local subprocess loop:

```sh
# count, sum: SOURCE=count or sum, INPUT=inputs; also count/empty, sum/boundary, sum/overflow
go run ./cmd/describe -source checkpoint-9/count.txt -vocabulary checkpoint-9/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-9/context.json -execute -inputs checkpoint-9/inputs.json -trace
# Both conditional-count and conditional-sum were executed with these context/inputs.
go run ./cmd/describe -source checkpoint-9/conditional-sum.txt -vocabulary checkpoint-9/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-9/conditional.context.json -execute -inputs checkpoint-9/conditional.inputs.json -trace
go run ./cmd/describe -source checkpoint-9/count.txt -vocabulary checkpoint-9/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-9/context.json -execute -inputs checkpoint-9/empty.json -trace
go run ./cmd/describe -source checkpoint-9/sum.txt -vocabulary checkpoint-9/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-9/context.json -execute -inputs checkpoint-9/overflow.json -trace
```

## Internal integer-result composition

This integration caller is explicitly programmatic internal composition, not new
public noun-phrase syntax. The ordinary library compiles conditional-count's body;
its source also passes public Compile directly. Instantiate that definition using
input [4,7,4,8,7] and threshold 4, bind its int64 result through consumeResult,
then instantiate existing integer-selection over separate input [1,3,4,5], mapping
its limit formal to that returned binder. Return the selection's sequence result.

Observed result: count returns 3, selection returns [4,5]. Assertions check the
consumer's actual binding identity, comparison operand reference/value, scalar
source activation, fresh local identities, accumulator cleanup before definition
return, binding before consumer entry, and a single producer execution. Selection
compares all values 1,3,4,5 against the bound threshold.

Changing only conditional-count's body to unconditional count, retaining signature
(including unused threshold), caller, and bindings, produces 5 and the same consumer
returns []. This demonstrates source-derived behavior, not conformance of the
changed body to its original descriptive contract.

## Verification and failures

Explicit tests cover all required results and ordered actions; empty/no included
values; negative contributions and cancellation; all-equal input; threshold
equality; exact int64 boundary results; positive/negative overflow; and overflow
before compensation. Repeated runs, input preservation, independent result pointers,
trace independence, and exact integer JSON output pass. Twenty-four small seeded
cases (20260909) use expected results computed independently of compiler output.

A two-comparison inclusion over [4,7,8] with thresholds 4 and 7 performs comparisons
4>4 false; 7>4 true then 7>7 false; 8>4 true then 8>7 true, and only updates 0+8=8.
It resolves through the same and node as collection conditions.

Rejections cover missing references, sequence/scalar participant mismatch,
unsupported contribution metadata and frames, absent collected destination,
body/declared-result mismatch in both integer/sequence directions, boolean or
sequence results supplied to an int64 binder/formal, and malformed internal
contribution types. An internal update targeting an input scalar is rejected.

Budget failure during the first included contribution exposes no result, performs
no update or result binding, cleans up, and prevents selection execution. A later
run is identical to the successful baseline. A deferred lookup inside a sequence
producer used by accumulation fails full preflight even on empty input: zero
steps, no trace, no result. All executable contribution/condition children remain
subject to preflight, including skipped paths.

Final verification after all implementation/test changes, exit 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.184s
ok  github.com/stated-lang/stated/cmd/describe  0.472s
ok  github.com/stated-lang/stated/engineering  0.742s
ok  github.com/stated-lang/stated/language     0.635s

go vet ./...
(no diagnostics)
```

No observed test failures remain. Production diff review found no count/sum-specific
runtime loops, definition-name dispatch, or whole-description shortcuts.

Changed existing implementation files: engineering/definitions.go, execute.go,
lex.go, metadata.go, model.go, resolve.go. Added engineering/accumulators.go,
engineering/accumulators_test.go, cmd/describe/accumulators_test.go, and checkpoint-9
vocabulary, four bodies, contexts, inputs, and this handoff. Historical descriptions,
tests, documents, profiles, and unrelated files are preserved. No dependencies,
network access, Git identity changes, or remote configuration were needed.

No new public concept-signature shapes, scalar-result noun phrases, arbitrary
arithmetic/update expressions, disjunction, general fold API, hashing, sorting,
operational recursion, optimization, backend, or broad type-system redesign. Work
and verification finished within 15 active minutes without interruption, within
the 60-minute bound. Diff review and local commit conclude this checkpoint.
