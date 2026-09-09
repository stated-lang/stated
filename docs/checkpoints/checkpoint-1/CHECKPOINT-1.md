# Checkpoint 1 handoff

Status: COMPLETE (checkpoint 1 only).

Implemented the specification, Go parser, global resolution/type checking,
five typed expression constructors, cycle rejection, interpreter, structured
diagnostics, CLI, two source examples, and automated acceptance tests. No external
dependencies. Calls and parameters resolve to indices; function bodies supply
meaning.

Verification on Go 1.24.3, 2026-09-05 (all commands exited 0):

```sh
go test ./...
# PASS: language and cmd/stated-expr
go vet ./...
# PASS: no diagnostics
go run ./cmd/stated-expr language/testdata/choose.ce 'choose among three' boolean:true boolean:false integer:10 integer:20 integer:30
# integer:10
go run ./cmd/stated-expr language/testdata/choose.ce 'choose among three' boolean:false boolean:true integer:10 integer:20 integer:30
# integer:20
go run ./cmd/stated-expr language/testdata/choose.ce 'choose among three' boolean:false boolean:false integer:10 integer:20 integer:30
# integer:30
go run ./cmd/stated-expr language/testdata/boolean.ce decision
# boolean:true
```

Tests cover all 12 acceptance items, including forward calls, declaration order,
renaming, changed callee bodies, fresh callers, invalid unused branches, cycles,
int64 limits, and CLI errors/precision. Generated cases use seed 20260905 with
explicit truth-table expectations.

Composition without compiler changes is tested by appending:

```text
define `fresh caller` accepting () returning integer.
Its result is the result of `choose among three` with (false, false, 101, 202, 303).
```

Executing `fresh caller` returns `integer:303`.

Evaluator source review: the conditional returns from one selected branch; the
call argument loop visits the slice left to right, evaluates each child once,
then enters the resolved callee. Output tests alone cannot establish these
evaluation-order properties in this pure terminating subset.

Choices: deterministic first diagnostic; byte-based source locations; explicit
typed CLI tokens preserve int64 precision. No checkpoint requirements remain
unmet. Excluded language features remain excluded; recursive implementation has
no input-depth or execution-work quota. This does not establish overall language
completeness, arbitrary semantic equivalence, or guaranteed absence of hardcoding.

Work began at 16:24:37 UTC and verification completed at 16:31:33 UTC; handoff and
local commit followed within the 45-minute limit. The checkpoint commit contains
this file; obtain its identifier with `git log -1 --format=%H`.
