# Checkpoint 3 handoff

Status: COMPLETE for this bounded front end; no algorithm execution or semantic
closure is claimed. All four approved descriptions are accepted verbatim. No
wording revisions were necessary.

Added the independent `engineering` front end and `cmd/describe` CLI, sealed
vocabulary/profile manifests, separate input contexts, four frozen source fixtures,
two new composition fixtures, and structural/reference/CLI tests. See GRAMMAR.md
for invocation, the controlled constructions, scopes, node contracts, policy
origins, public generalization evidence, and anti-hardcoding review.

Incremental resolution creates an empty private store, traverses input positions,
and branches on membership of the current value. True stops the check; false
inserts that value into the same store before advancement. Shared-value resolution
creates and exhaustively fills a store from the first input, then traverses the
second input against that completed store. Hash and collected-sequence variants
share those phases. Linear membership has its own traversal/equality/stopping
scope; hash lookup exposes the same boolean scope contract but defers its body.

Vocabulary-only extension: the tested `integer tracker` term denotes the existing
set operation. New composition: incremental collection with linear membership,
and also standalone input membership without construction, require no production
changes. Renamed inputs and a separately selected 512-bucket policy are tested.
These public checks are not independent proof against hardcoding.

Verification on 2026-09-05:

* Before changes: `go test ./...` exited 0; checkpoint 1's two packages reported
  cached passes.
* First falsifiable check: `go test ./engineering -run TestPairBindingFirstCheck
  -count=1` exited 0, verifying distinct relative-position binders and outer stop.
* `go test ./... -count=1` exited 0:

  ```text
  ok  github.com/stated-lang/stated/cmd/stated-expr   0.189s
  ok  github.com/stated-lang/stated/cmd/describe  0.544s
  ok  github.com/stated-lang/stated/engineering  0.903s
  ok  github.com/stated-lang/stated/language     1.031s
  ```

* `go vet ./...` exited 0 with no diagnostics.
* Four actual CLI runs used `go run ./cmd/describe -source
  engineering/testdata/NAME.txt -context engineering/testdata/CONTEXT.context.json
  -vocabulary engineering/testdata/vocabulary.json -profile
  engineering/testdata/profile.json`, all exiting 0 with valid JSON:

  | NAME | CONTEXT | Observed outer phase kinds |
  |---|---|---|
  | pairwise | single | traverse |
  | incremental | single | create_store, traverse |
  | shared-hash | two | create_store, traverse, traverse |
  | shared-linear | two | create_store, traverse, traverse |

  Both hash cases selected fixed-chained-integer-hash-set; shared-linear selected
  collected-integer-sequence. All four emitted false-on-exhaustion contracts.
  These are inspected structures, not observed algorithm results.

During development one new test initially failed to compile because its
strings.Replace call omitted the count argument; it was corrected to ReplaceAll
before the successful final runs. No known test failures remain.

Final diff review confirms additions only under engineering, cmd/describe, and
checkpoint-3; checkpoint 1 and both historical proposals are unchanged. The local
commit containing this handoff identifies the checkpoint. Work completed within
the 60-minute bound.

Deferred: algorithm execution, complete hash-set operational body/compositional
construction, physical storage, backend realization, resource-failure behavior,
and a general English or module language. The compiler type-checks participant
bindings and preserves specified strategy; it does not prove arbitrary strategy
correctness against an outcome property. Historical files remain unchanged.
