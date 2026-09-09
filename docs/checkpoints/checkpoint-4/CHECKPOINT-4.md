# Checkpoint 4 handoff

Status: COMPLETE for execution of the existing supported compositions. This does
not establish language or standard-library completeness. The work was interrupted
across turns; compliance with the original 60-minute elapsed-time bound cannot be
claimed.

## Delivered behavior

The node-driven interpreter executes search, sequence, traversal, private store
creation, append, exact equality, branch, targeted stop, definition instances, and
membership through the selected resolved body. There is no native membership
algorithm. Definition identities, filenames, and outcome properties do not select
behavior. EXECUTION.md records the node contracts, runtime ownership, trace and
budget rules, and compiler-produced composition boundary.

Collected sequences use private Go slices as explicitly supplied foundational
storage. Their physical storage has not been constructed in controlled language.
No representation changes were necessary. The model's package comment now reflects
execution support; strict JSON token validation uses UseNumber to avoid even an
intermediate floating-point conversion. Grammar, resolver, definition instantiation,
vocabulary, policies, all application fixtures, and historical documents are unchanged.

## Unchanged executable descriptions

**Pairwise:** Check for duplicates in the input sequence by comparing each element
with every later element. Stop at the first equal pair.

**Incremental:** Check for duplicates in the input sequence by scanning from first
to last and keeping previously encountered values in a collected sequence. Stop
when the current value is already present; otherwise add it to the sequence.

**Shared value:** Determine whether the two sequences share a value by collecting
the first sequence's values in encounter order, then checking the second sequence
in encounter order for membership in the collected sequence using linear search.
Stop at the first matching value.

**Standalone membership:** Determine whether the candidate belongs to the input
sequence by searching the input sequence in encounter order for a value equal to
the candidate. Stop at the first matching value.

## Actual execution evidence

Real CLI runs, with and without tracing, returned:

| Source and inputs | Result | Steps | Trace excerpt |
|---|---|---|---|
| pairwise: [4,7,4,7] | true | 12 | step 8: positions (0,1), false; step 11: (0,2), true; step 12: stop check activation 1 |
| incremental-linear: [4,7,4] | true | 35 | step 11: membership false; 12: insert 4; 22: query 7 versus stored 4 false; 23: insert 7; 33: query 4 versus stored 4 true; 34: nested stop; 35: outer stop |
| shared-linear: [8,3,8], [5,3,9] | true | 42 | steps 6,8,10: insert 8,3,8; steps 21,24,27: query 5 versus stored 8,3,8 false; steps 37,40: query 3 versus stored 8 false, then 3 true; steps 41,42: nested then outer stop |

These excerpts summarize actual evaluator events. The source-defined comparison
has the stored occurrence on its left and the caller's query on its right. Tests
assert the exact comparison count/order, no final duplicate insertion, no visit
to 9, and completion of all build insertions before searching.

Incremental definition returns are false, false, true, with distinct activations
7,14,23 of static instance4. The caller store survives all calls. Dedicated tests
also create local stores in repeated definition activations and verify distinct
owners and release before the next call. Cleanup is checked on budget failure;
subsequent runs remain identical. Repeated runs compare complete traces and results;
tracing off preserves results and step counts.

The changed-body test binds candidate 1, alternate 9, and sequence [9]. The existing
body compares with candidate and returns false; changing only its comparison to
alternate returns true. Runtime equality operands are asserted as 1 and 9. This
executes the resolved changed source; it does not prove membership conformance.

Other tests cover empty and singleton duplicate checks, standalone empty membership,
full build with an empty second input, full second traversal with an empty first
input, int64 extremes, aliased read-only inputs, malformed runtime inputs, unreachable
unsupported nodes, and deferred hash behavior nested inside a definition. Deferred
preflight failures have zero steps and no trace. Unused hash policy metadata does
not prevent linear execution. A reproducible seed (20260905) supplies 100 small
cases with four independent result-oracle checks each, separate from strategy tests.

## Commands and observed results

Run from the repository root. Runtime JSON is keyed by declared context IDs;
checkpoint-4/inputs contains the three demonstrated inputs. Scalars are JSON
integers; sequences are arrays of integers. The default execution budget is 100000.
Omitting -execute preserves composition inspection; -trace includes action events.

Successful source-defined search (exit 0, result true, 42 steps):

```sh
go run ./cmd/describe -vocabulary engineering/testdata/vocabulary.json -profile engineering/testdata/profile.json -source engineering/testdata/shared-linear.txt -context engineering/testdata/two.context.json -execute -inputs checkpoint-4/inputs/shared.json
```

Its actual trace (exit 0, same result and steps):

```sh
go run ./cmd/describe -vocabulary engineering/testdata/vocabulary.json -profile engineering/testdata/profile.json -source engineering/testdata/shared-linear.txt -context engineering/testdata/two.context.json -execute -inputs checkpoint-4/inputs/shared.json -trace
```

Deferred hash execution (exit 1, no boolean output):

```sh
go run ./cmd/describe -vocabulary engineering/testdata/vocabulary.json -profile engineering/testdata/profile.json -source engineering/testdata/shared-hash.txt -context engineering/testdata/two.context.json -execute -inputs checkpoint-4/inputs/shared.json
```

Observed diagnostic: category execution_deferred, message "only collected-sequence
storage has a runtime realization", reference body.items[0].items[0]. The same
command without -execute and -inputs still exits 0 with composition JSON.

Budget failure (exit 1, no boolean output):

```sh
go run ./cmd/describe -vocabulary engineering/testdata/vocabulary.json -profile engineering/testdata/profile.json -source engineering/testdata/shared-linear.txt -context engineering/testdata/two.context.json -execute -inputs checkpoint-4/inputs/shared.json -steps 1
```

Observed diagnostic: category execution_budget, message "execution step budget
exhausted after 1 steps", reference body.items[0]. The go run wrapper additionally
prints "exit status 1" for each failed command; the runner's error is structured JSON.

Final verification commands both exited 0:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.560s
ok  github.com/stated-lang/stated/cmd/describe  0.902s
ok  github.com/stated-lang/stated/engineering  1.342s
ok  github.com/stated-lang/stated/language     1.586s

go vet ./...
(no diagnostics)
```

Changed files: engineering/execute.go and execute_test.go; engineering/metadata.go
and model.go; cmd/describe/main.go and main_test.go; checkpoint-4/EXECUTION.md,
this handoff, and three checkpoint-4/inputs JSON files. No dependencies, hash
implementation, compiler backend, optimization, or new surface language were added.
The commit containing this handoff identifies the delivered checkpoint.
