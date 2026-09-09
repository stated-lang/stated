# Checkpoint 8: ordered compositional retention conditions

Status: COMPLETE within this checkpoint's bounded condition language. No claim of
general-purpose completeness or authorization for another checkpoint.

## Accepted descriptions

Both approved specimens are accepted verbatim, without wording corrections.

Comparison first (`comparison-first.txt`):

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold and it is absent from the collected sequence, using linear search.

Membership first (`membership-first.txt`):

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is absent from the collected sequence, using linear search, and it is greater than the threshold.

Shared context: input is a read-only sequence of signed int64 values; threshold is
signed int64. Result is an independently stored integer sequence. Existing
encounter-order traversal, exhaustive collection, append, input-preservation,
copy-on-return, cleanup, and resource conventions remain in force. The examples
reuse checkpoint-7/collection.context.json, collection.inputs.json, vocabulary.json,
and engineering/testdata/profile.json; no new concept-signature shape or vocabulary
snapshot is needed.

## Inspection and smallest change

Inspected retention parsing/resolution, source definition binding/compilation,
instantiation and identity/provenance traversal, interpreter preflight/evaluation,
and checkpoint 7 tests. Initial worktree was clean. Baseline tests passed:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.498s
ok  github.com/stated-lang/stated/cmd/describe  1.233s
ok  github.com/stated-lang/stated/engineering  0.989s
ok  github.com/stated-lang/stated/language     1.471s
```

Previously production parsed one comparison or absence test, while the resolver
selected insertion polarity based on that atomic kind. The change extracts a
shared atomic parser, records a repeated ordered condition list, gives absence
ordinary retention polarity through boolean inversion, and puts one existing
insertion behind the complete condition. The first falsifiable check passes:
both approved sources return [7,8] with the explicitly different action sequences
below. Existing single-condition and unconditional descriptions still pass.

## Grammar and binding

After `Retain each VALUE only when it`, parse one atomic condition, followed by
zero or more conjunction separators and atoms. Each separator is exactly `and it`
or `, and it`; the comma is optional for either atomic kind. A period ends the
retention sentence. A comma alone, semicolon, unsupported connective, missing `it`,
or missing next atom is not a conjunction. Whitespace/case rules are unchanged.
There is no grouping, disjunction, or general source negation.

An atom is either an admitted integer_relation followed by a declared int64
reference, or an admitted absence term, grammatical `from`, a retention destination
reference, grammatical `, using`, and a declared lookup term. The atom itself
consumes the lookup modifier, so it attaches only to that membership condition.
The surrounding repetition consumes conjunction separators without inspecting
which atom precedes or follows them. Thus either kind occupies any position and
three or more atoms require no new rule.

`it` always refers to the same current occurrence. Resolution supplies that same
int64 occurrence reference to every atom and the same current construction store
to every absence query. There is no intervening insertion. Scalar references and
lookup realizations retain their existing metadata, type, and signature checks.
Technical phrases remain vocabulary data; conjunction and punctuation are grammar.

## Representation and execution contracts

Every condition returns boolean: true permits retention; false rejects it.

| Representation | Contract |
|---|---|
| Existing greater_than | Exact signed int64 comparison of current value and the declared scalar reference. |
| New not | Boolean node with exactly one boolean child in Items. Evaluate it once, propagate errors, then invert its boolean value. Absence places existing source-defined membership here. |
| New and | Boolean node with at least two boolean children in Items, in source order. Evaluate each once until one returns false; immediately return false then. Return true only after every child returns true. Propagate errors immediately. |
| Existing branch/insert | The complete condition is the branch test. Its true child contains exactly one insertion; its false child is an empty continuing activity. |

A single atom needs no conjunction wrapper. Repeated identical atoms remain
separate children; no sorting, fusion, deduplication, caching, or membership
memoization occurs. The same membership body is instantiated separately for each
textual use through the ordinary definition library. Each static use receives fresh
local identities, and every execution receives fresh runtime activations. Nested
membership success remains a stop targeted at its own search, not collection.

The only new foundational boolean operations are not and ordered and. They perform
no lookup, traversal, storage update, or stopping. Errors do not become booleans;
a nonboolean control/value from a condition is an execution-state error. The
existing source-defined membership implementation still supplies lookup behavior.
No combined-filter node, condition-pair recognition, or whole-description branch
exists in production code.

Preflight validates boolean result/operand types and arities, then recursively
checks every child, including those that short-circuiting would skip. Both nodes
use the existing Items field, so visitNodes already reaches their children for
source qualification, declaration/use provenance, formal substitution, dependency
checks, cloning, and identity freshening. They introduce no binders or scopes of
their own. Tests verify qualified source/use origins after ordinary instantiation.

The existing budget charges each new node entry. Consequently historical absence
results/actions remain the same, but the explicit inversion adds one step per
reached absence condition. Historical recorded step totals describe their original
commits. Tracing itself still costs no steps and does not affect behavior.
No new trace events were needed: comparison results, definition entry/return
(including empty queries), equality, visits, and insertion establish the strategy.

## Actual CLI strategy evidence

Both traced CLI runs exited 0 on input [4,7,4,8,7], threshold 4:

| Description | Result | Steps | Greater-than / membership counts |
|---|---|---:|---|
| Comparison first | [7,8] | 56 | 5 / 3 |
| Membership first | [7,8] | 70 | 4 / 5 |

The following table records actual order per outer occurrence. M is the membership
result, so absence permits retention exactly when M is false. Equality is shown
stored-value first. An empty query has definition entry/return and no equality.

| Position/value | Comparison first | Membership first |
|---|---|---|
| 0 / 4 | 4>4 false; continue | Empty query, M false; 4>4 false; continue |
| 1 / 7 | 7>4 true; empty query, M false; insert 7 | Empty query, M false; 7>4 true; insert 7 |
| 2 / 4 | 4>4 false; continue | Query: 7=4 false, M false; 4>4 false; continue |
| 3 / 8 | 8>4 true; query: 7=8 false, M false; insert 8 | Query: 7=8 false, M false; 8>4 true; insert 8 |
| 4 / 7 | 7>4 true; query: 7=7 true, M true; continue | Query: 7=7 true, M true; skip comparison; continue |

Comparison-first greater-than events occur at steps 7,12,23,28,42. Membership
instance5 executes with activations 13,27,39, returning false,false,true. Insertions
occur at steps 19 and 38. Membership-first runs that static membership use with
activations 8,18,28,40,52; greater-than occurs at steps 13,24,38,52; insertions at
25 and 53. All five outer visits occur in both traces.

Actual commands:

```sh
go run ./cmd/describe -vocabulary checkpoint-7/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-7/collection.context.json -source checkpoint-8/comparison-first.txt -execute -inputs checkpoint-7/collection.inputs.json -trace
go run ./cmd/describe -vocabulary checkpoint-7/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-7/collection.context.json -source checkpoint-8/membership-first.txt -execute -inputs checkpoint-7/collection.inputs.json -trace
```

CLI tests additionally check untraced results and equal step costs, differing action
orders, collection JSON shape, and composition inspection containing and/not.

## Composition stress and source-body evidence

Public Compile tests specify expected actions independently of the parsed tree:

* Two comparisons, thresholds 4 and 7, input [4,7,8]: first 4 fails and skips the
  second comparison; 7 reaches and fails the second; 8 passes both and inserts once.
  Result [8], five comparisons total.
* Three conditions (above 4, absence, above 7), input [4,7,8,8]: 4 stops at the first
  comparison; 7 makes an empty query then fails the last comparison; 8 makes an empty
  query, passes the last comparison and inserts; the final 8 finds membership and
  skips the last comparison. Result [8], six greater-than comparisons, three queries,
  one equality, one insertion.
* Two absence conditions, input [7,8,7]: first 7 makes two independent empty queries
  then inserts once. For 8 both queries separately compare stored 7 and return false,
  with no insertion between them, then insert 8 once. Final 7 matches in the first
  query and skips the second. Result [7,8], five queries, three equalities, two inserts.
* Two identical comparisons both execute when reached. A separate [7,7,8] test
  verifies that successful membership on the middle occurrence does not stop outer
  traversal; the later 8 is still examined and inserted.

The existing checkpoint-7 application and parameterized concept are unchanged.
Tests replace only selection's source body with comparison-first, then membership-
first, preserving its signature and realization bindings. Candidate 99 remains
false with final comparisons [7,8]; candidate 7 remains true after one final
comparison. Producer action sequences match the complete independent expectations
above before either final search starts. Definition return and result binding
precede caller search; its equality operands read the actual returned source and
runtime source activation. The repeated-absence body also executes through this
caller, preserving separate membership instances and activations.

These checks establish source-derived strategy changes, not mathematical contract
conformance. The requested checkpoint-7 documentation correction now explicitly
labels its two-instance forwarding test as a binding probe: its declared shared-
value outcome differs from its candidate-membership strategy. Its overall result
does not establish outcome conformance. All useful binding assertions are preserved.

## Failures, verification, and boundary

Explicit tests cover empty input; all values failing the first comparison with no
queries; all-equal qualifying values; threshold equality; min/max signed int64;
repeated runs; tracing independence; preserved input; and independent returned
storage. Twenty-four seeded cases (20260908) supplement explicit strategy tests
with an independent ordered-distinct-above-threshold result oracle.

Local diagnostic tests reject missing conditions after and, unsupported or,
incomplete atomic conditions, sequence-as-scalar references, unattached lookup
modifiers, and trailing text. Assertions check the category and exact local source
span. Boolean preflight tests reject malformed arities and nonboolean operands or
results before execution.

Budget failure inside the second occurrence's evaluated membership propagates
through `not` and `and` as execution_budget for both source orders. Only the first
occurrence's insertion exists in the partial trace; no insertion for the failed
occurrence and no caller search occur. Neither result field is populated; all
created stores are released. A subsequent run matches the prior successful run.
A deferred lookup in comparison-first's later condition, with input [4] and
threshold 4, fails execution_deferred before any action: zero steps, empty trace,
and no successful result, despite the first comparison being false at runtime.

Final verification after all code/test changes, exit 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.442s
ok  github.com/stated-lang/stated/cmd/describe  0.876s
ok  github.com/stated-lang/stated/engineering  1.118s
ok  github.com/stated-lang/stated/language     1.254s

go vet ./...
(no diagnostics)
```

Development initially hit an unused import in the new test file; removing it fixed
that build failure. No known failures remain. Diff inspection found no condition-
pair or complete-description shortcuts. git diff --check passed.

Changed implementation files: engineering/lex.go, resolve.go, execute.go. Added
engineering/conditions_test.go, cmd/describe/conditions_test.go, two checkpoint-8
specimens, and this handoff. The only edits to prior checkpoint material are the
requested explanatory correction in checkpoint-7/CHECKPOINT-7.md and a comment in
engineering/parameters_test.go; its assertions and all historical specimens remain
unchanged. No dependencies, network, Git identity changes, or remote configuration.

No disjunction, arbitrary grouping, general negation syntax, higher-order predicates,
new scalar operators, signature shapes, hashing, sorting, optimization, backend,
or broad parser/boolean-control redesign. Work and verification finished within
15 active minutes without interruption, within the 60-minute limit. Diff review
and local commit end this checkpoint; no further expansion is started.
