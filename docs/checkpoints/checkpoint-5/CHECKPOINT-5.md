# Checkpoint 5 handoff

Status: COMPLETE for collection-valued definitions executing and composing through
reusable machinery. This does not establish a general-purpose language or authorize
another checkpoint.

## Initial inspection and plan

Read the specification, grammar, vocabulary/profile, definition machinery,
interpreter, and checkpoint handoffs. Before editing, `go test ./... -count=1`
passed all four packages (stated-expr 1.133s, describe 1.497s, engineering 0.860s,
language 0.485s).

The three assumptions were explicit: newDefinitionLibrary accepted boolean
signatures only; resolver.resolve always created a witness-search root; runtime
stores belonged to search activations whose exit cleared them. Execute and
definition_instance also expected boolean values.

Plan: add a value-producing scope and explicit copying return, reuse storage,
traversal, branching and source-defined membership, and extend ordinary definition
result checking and caller binding. First falsifiable check: accept both approved
sources unchanged, obtain different expected sequences on the same input, and
verify all five source positions are visited. TestCollectionFirstCheckAndStrategy
passes that check with independently written action expectations.

## Accepted descriptions and observed behavior

Conditional:

> Collect the input values in encounter order into a fresh sequence. Retain each value only when it is absent from the collected sequence, using linear search.

Unconditional:

> Collect the input values in encounter order into a fresh sequence. Retain every occurrence.

No wording corrections. Shared context is integer-sequence input and result;
inputs are preserved and returned storage is independent. EXECUTION.md records
source, vocabulary, and profile origins for every operational commitment.

Actual CLI results for input [4,7,4,8,7]:

| Source | Result | Steps | Actual trace excerpt |
|---|---|---|---|
| conditional.txt | [4,7,8] | 67 | Visit positions 0–4. Membership false at step 10; insert 4 at 11. Query 7 against 4 at 21; insert 7 at 22. Query 4 against 4 at 32; skip. Query 8 against 4 then 7 at 44/47; insert 8 at 48. Query 7 against 4 then 7 at 58/61; skip. Return, completion, and temporary-store release at 67. |
| unconditional.txt | [4,7,4,8,7] | 19 | Insertions at steps 5,7,9,11,13: 4,7,4,8,7; no equality or definition calls. |

The comparison node's left operand is the stored occurrence and its right operand
is the query. The table uses query-first wording only for readability. Tests assert
both operands, equality results, query/insert ordering, all five outer positions,
no outer stop, and no unconditional membership calls. Empty unconditional execution
actually returned an explicitly typed [] in 4 steps.

## Composition and lifetime evidence

Both descriptions resolve to a value scope containing create, traverse, and return.
Conditional retention supplies membership/branch/insert children; unconditional
retention supplies only insertion. The value-scope evaluator does not choose lookup
or perform filtering. The old boolean search machinery remains in use for nested
membership. Definition names and source filenames never select evaluator behavior.

The ordinary metadata envelope registers stable-integer-collection with a sequence
result and conditional.txt as source. The integration test renames it to a fresh
identity, instantiates it through the existing library, then uses internal
bind_result composition to feed its result to the existing source-defined membership
definition. This caller is an internal test, not public application prose.

The trace asserts collection completion, callee store release, caller result binding,
and caller search entry in that order. Searching for 8 succeeds; searching for 99
exhausts the returned sequence. Actual compared contents are asserted after cleanup.
Local stores, binders, and scope identities are disjoint across two instantiations.
Changing only the collection definition's body to unconditional.txt, keeping the
same fresh identity and signature, changes its returned sequence from [4,7,8] to
[4,7,4,8,7] and changes the caller's observed comparisons. This establishes body-derived
behavior, not mathematical contract conformance.

Return copies contents into a separate slice before cleanup. Tests mutate one
returned result while verifying unchanged inputs and a second run's result. Another
internal lifetime test passes a caller-owned local collection to the source-defined
producer and returns the caller's original contents afterwards, proving the callee
neither clears nor modifies them. Nested budget failure releases both owned stores;
a subsequent execution remains identical.

Other focused checks cover empty/singleton/all-equal/all-distinct/extreme-int64 input,
repeated compiled execution with identical traces, tracing-off result/step equality,
result-type mismatches in both directions, boolean-to-sequence binding rejection,
budget exhaustion during construction and return copying, unreachable unsupported
nodes, and deferred operations inside a definition. A seed of 20260906 supplies 80
small input cases with two independent result-oracle checks each, separate from
strategy assertions. Existing boolean/deferred execution tests remain intact.

## Actual commands and verification

From repository root, all these CLI commands exited 0:

```sh
go run ./cmd/describe -vocabulary checkpoint-5/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-5/context.json -source checkpoint-5/conditional.txt -execute -inputs checkpoint-5/inputs.json
go run ./cmd/describe -vocabulary checkpoint-5/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-5/context.json -source checkpoint-5/conditional.txt -execute -inputs checkpoint-5/inputs.json -trace
go run ./cmd/describe -vocabulary checkpoint-5/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-5/context.json -source checkpoint-5/unconditional.txt -execute -inputs checkpoint-5/inputs.json
go run ./cmd/describe -vocabulary checkpoint-5/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-5/context.json -source checkpoint-5/unconditional.txt -execute -inputs checkpoint-5/inputs.json -trace
go run ./cmd/describe -vocabulary checkpoint-5/vocabulary.json -profile engineering/testdata/profile.json -context checkpoint-5/context.json -source checkpoint-5/unconditional.txt -execute -inputs checkpoint-5/empty.json
```

Final verification commands both exited 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   1.334s
ok  github.com/stated-lang/stated/cmd/describe  0.518s
ok  github.com/stated-lang/stated/engineering  0.774s
ok  github.com/stated-lang/stated/language     1.003s

go vet ./...
(no diagnostics)
```

`git diff --check` also exited 0. During development, the vocabulary-renaming
test initially replaced the substring “collect” inside “collected”; changing that
test's substitutions to word boundaries fixed the test data. No known failures
remain. Verification completed within 15 minutes of active work, with no
interruption; final diff review and commit followed within the 60-minute bound.

## Boundary

Changed production files: engineering/definitions.go, execute.go, lex.go,
metadata.go, and resolve.go. Added focused tests: engineering/collections_test.go
and cmd/describe/collections_test.go. Added checkpoint-5 source fixtures,
vocabulary with source-definition metadata, input context and two runtime inputs,
this handoff, and EXECUTION.md. The CLI code is unchanged because its existing
execution encoder uses the extended result marshaler.

Historical checkpoints, proposals, existing application fixtures, profile, and
linear-membership source are unchanged. No dependencies, hashing, sorting,
recursion, backend, optimization, additional algorithm specimens, or public
caller grammar were added. Storage remains foundational Go slices. The local
commit containing this handoff identifies the work; Git identity/remotes were not
configured.
