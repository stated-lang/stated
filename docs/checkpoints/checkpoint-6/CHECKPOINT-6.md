# Checkpoint 6: source-defined sequence concepts

Status: COMPLETE within this checkpoint's authoring scope. No claim of a complete
general-purpose language or approval for another checkpoint.

## Accepted application descriptions

No wording revisions were necessary. context.json declares `the candidate` as a
signed int64 and `the input sequence` as a read-only sequence of signed int64 values.
All three results are boolean.

> Determine whether the candidate belongs to the distinct values of the input sequence by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value.

> Determine whether the candidate belongs to a copy of the input sequence by searching that copy in encounter order for a value equal to the candidate. Stop at the first matching value.

> Determine whether the candidate belongs to a copy of the distinct values of the input sequence by searching that copy in encounter order for a value equal to the candidate. Stop at the first matching value.

Files: distinct.txt, copy.txt, nested.txt respectively.

## Inspection and smallest change

Read the parser, resolver, metadata, ordinary definition library, interpreter, and
checkpoint 5 handoff/execution contract. The pre-edit worktree was clean. Baseline
`go test ./... -count=1` passed all four packages: stated-expr 1.138s, describe 0.522s,
engineering 1.590s, language 0.803s.

Previously `parser.ref` recognized only context phrases and produced input IDs;
`resolver.input` checked the requested participant type and returned an input
reference. A returned sequence could only be bound through internal composition.
The smallest missing relationship was a sequence participant containing a producer
and a reference to its returned value. rawRef now optionally holds a recursive
sequence expression. Sequence positions use sequenceRef and participant; ordinary
scalar references retain their existing path. No interpreter or Node change was
necessary: lowering uses definition_instance and bind_result unchanged.

## Shared grammar and definitions

One rule handles both concepts: a metadata-admitted sequence-concept phrase is
followed by one sequence expression supplying its source. That expression can be
a context input, an explicit visible-result reference, or another use of this same
rule. Recursion consumes nested noun phrases; operational definition cycles remain
errors. No special nested-copy rule, parser callback, algorithm identity test, or
whole-description match exists.

The opt-in vocabulary category `sequence_concept` has the fixed frame
`source: sequence<int64>, result: sequence<int64>`. Its terms declare forms,
result_forms, explanatory contracts, and the existing realization envelope:

| Phrase | Ordinary source definition | Operational contract |
|---|---|---|
| the distinct values of | stable-integer-collection, ../checkpoint-5/conditional.txt | Retain first occurrences in encounter order, using the existing source-defined linear membership. |
| a copy of | integer-sequence-copy, ../checkpoint-5/unconditional.txt | Preserve every occurrence in encounter order. |

Both definitions finish construction before consumption, preserve inputs, and
retain checkpoint 5's copy-on-return ownership. The vocabulary snapshot reuses
historical bodies and the existing profile unchanged. No new algorithm body was
added. Definition/body conformance to a mathematical contract remains trusted.

Definition identity comes only from the term's realization metadata. The existing
library validates a single read-only integer-sequence formal, a sequence result,
and the formal-to-source binding. Its normal body compiler checks the declared
result against the resolved body, rejects dependency cycles, and caches compiled
bodies. The same instantiate function clones and freshens scopes, stores, binders,
and references. This compile-time template reuse does not cache runtime results.

Resolver.participant resolves the source recursively and instantiates the declared
body with that typed source reference. It introduces a fresh returned-result binder.
The bindings lower around the consumer in dependency order. For the nested source,
distinct finishes and binds its returned sequence, copy reads that binding and
finishes, then the final search reads the copy's binding. Each producer appears
once in the executable tree for its textual use.

Sequence expressions also occupy the existing sequence positions in duplicate
outcomes, binary outcomes, traversal sources, build sources, and collection
production sources. An activity-local producer completes immediately before that
activity; outcome producers complete before the witness search begins. Existing
phase ordering is retained. Repeating a concept phrase constitutes another use;
only an explicit result reference reuses an earlier result. No construction is
eliminated because the boolean could be obtained more cheaply.

## Reference and provenance rules

A top-level concept expression in the requested outcome exports its result after
that entire expression has been resolved. Outcome participants resolve left to
right. The result is visible in subsequent outcome participants and the strategy
of this description. The runtime binding encloses all those consumers. It does
not become a caller input or escape into another definition's discourse scope.

Nested operands do not separately export results: in the nested specimen, only
the outer copy is visible. Activity-local expressions do not export additional
anaphoric results. These restrictions prevent accidental reference capture.

The sequence_concept category admits result references through each term's
result_forms metadata. Here `those values` selects distinct-values results and
`that copy` selects copy results. Context inputs admit only their declared context
forms. Historical maintained/completed store references and retention destination
references keep their separate rules and forms.

Phrase matching collects admitted input, concept, and result-reference candidates
at the current position. Competing lexical interpretations are errors, without
longest-match or proximity guessing. Identical result forms on multiple concepts
select a candidate family. Resolution intersects that family with visible result
declarations and requires exactly one. Zero candidates are unresolved; multiple
candidates are ambiguous and report their distinct identities and declaration
origins. Type compatibility alone never chooses a referent. Scalar inputs supplied
to sequence operands and sequence expressions in scalar positions fail type checks.

The binary-outcome syntax can introduce two copy results. A following `that copy`
is therefore a reachable ambiguity, covered by a public Compile rejection test.
Conversely, a second outcome concept can consume the uniquely visible first result.

Concept uses preserve source spans and vocabulary origins. Operational children
retain qualified body-file provenance through ordinary instantiation. A result
reference has its own source span, the same binder identity as its declaration,
and Via origins linking the declaration and vocabulary. Anaphora adds no producer
node, so it cannot cause another execution.

## Observed CLI evidence

All nine traced CLI executions exited 0. Input is [4,7,4,8,7], except empty.json.

| Source | Candidate 99: result / steps / final comparisons | Candidate 4: result / steps / final comparisons | Empty: result / steps |
|---|---|---|---|
| distinct | false / 81 / [4,7,8] | true / 76 / [4] | false / 9 |
| copy | false / 39 / [4,7,4,8,7] | true / 28 / [4] | false / 9 |
| nested | false / 96 / [4,7,8] | true / 91 / [4] | false / 15 |

Trace excerpts for candidate 99:

* Distinct: instance1 enters at step 2, activation 2. At step 69 its three-value
  collection completes, temporary storage is released, the definition returns,
  and result2 binds returned storage with source activation 55. Final check enters
  at step 70 and compares 4,7,8.
* Copy: instance1 enters at step 2, activation 2. At step 21 its five-value
  collection completes, cleans up, returns, and binds result2 with source activation
  11. Final check enters at step 22 and compares 4,7,4,8,7.
* Nested: distinct completes/releases/returns/binds at step 69. Copy instance3
  enters at step 71, activation 57, and traverses the first returned storage's
  values 4,7,8. It completes/releases/returns/binds result4 at step 84, source
  activation 64. Final check enters at step 85, activation 65, and compares
  4,7,8 from that same returned storage activation.

With candidate 4, these construction phases still complete; only the final search
stops earlier. Empty inputs complete every producer with length zero, then return
false. Consumer comparisons are distinguished by resolved occurrence binder and
returned storage identity/activation, independently of producer-internal values.

Actual command family (executed for every SOURCE/INPUT combination shown):

```sh
for SOURCE in distinct copy nested; do
  for INPUT in absent present empty; do
    go run ./cmd/describe -vocabulary checkpoint-6/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-6/context.json -source "checkpoint-6/$SOURCE.txt" -execute -inputs "checkpoint-6/$INPUT.json" -trace
  done
done
```

The commands were executed individually by a local subprocess loop. CLI tests also
exercise all three descriptions with tracing disabled, inspection output, and
budget diagnostics with no successful stdout.

## Verification and architectural boundary

Public Compile tests independently specify expected definition identities,
invocation counts, intermediate lengths, producer visits and positions, final
comparisons, and lifecycle order. They check one producer execution per use,
complete construction and cleanup before consumption, preserved inputs, identical
repeat traces, and independent executions after budget failures. Internal distinct
comparisons number six on this input; the final comparisons use a separate binder.

Vocabulary/source renaming and a fresh definition identity work without production
code changes. Replacing the distinct definition's source body with unconditional
collection, keeping its identity and signature, makes the nested absent-candidate
consumer compare [4,7,4,8,7]. No internal comparisons remain in that altered body.
This proves source-derived behavior, not conformance to the distinct contract.
A producer body itself containing a copy concept also passes ordinary public
compilation, instantiation, and result consumption after identity freshening.

Rejections cover unknown terms, missing sources, unresolved/incompatible/ambiguous
references, hidden nested results, boolean definitions used as sequence concepts,
invalid formal bindings, absent realization metadata, lexical overlap, trailing
text, and operational definition cycles. Budget failure inside either producer
prevents consumer execution and exposes neither result alternative. Selecting a
deferred lookup through vocabulary is rejected in the nested public composition
before any runtime steps, even on empty input.

Foundational meanings remain exact int64 equality, ordered traversal, conditional
control, local stopping, sequence allocation/append, copy-on-return, returned-value
binding, cleanup, budgets, and traces. Go slices and physical storage/backend
realization remain foundational/deferred as documented in checkpoint 5. The
interpreter and CLI implementation are unchanged. Existing boolean and collection
CLI suites pass. No hashing, sorting, new algorithms, optimization, universal
expression/declaration language, generalized retention conditions, or backend was
introduced. No general-purpose completeness claim is made.

Final verification, after all code and test changes, exited 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr  0.181s
ok  github.com/stated-lang/stated/cmd/describe 0.714s
ok  github.com/stated-lang/stated/engineering 0.620s
ok  github.com/stated-lang/stated/language    0.338s

go vet ./...
(no diagnostics)
```

`git diff --check` passed. Production-code inspection found no concept spelling or
example definition identity used for dispatch. Two development test failures were
test-data issues: an undeclared membership noun and an assertion expecting spaces
in compact diagnostic JSON. Both were corrected; no known failures remain.

Changed production files: engineering/lex.go, metadata.go, definitions.go,
resolve.go, and new sequences.go. Added engineering/sequences_test.go and
cmd/describe/sequences_test.go. Added checkpoint-6 vocabulary/context, the three
application specimens, absent/present/empty inputs, and this handoff. Historical
bodies, documents, specimens, the interpreter, and CLI implementation are preserved.
The original worktree was clean and there was no unrelated work to modify. No
network access, dependencies, Git identity changes, or remote configuration.
Verification and commit preparation finished within 15 active minutes, within the
60-minute bound. The commit containing this handoff identifies the change.
