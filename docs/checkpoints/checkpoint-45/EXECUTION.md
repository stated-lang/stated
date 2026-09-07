# Checkpoint 45 execution evidence

The standalone integration tests compile generated source in fresh temporary
directories using only the Go standard library, then execute the resulting
binaries as subprocesses.

## Checkpoint-44 parity

The unchanged checkpoint-44 corpus passes with its original results and exact
successful step counts:

| Program and input | Result | Steps |
| --- | --- | ---: |
| ordered construction, `initial=3`, `increment=4` | `[3,8,3]` | 35 |
| source-seeded Fibonacci, `length=8` | `[0,1,1,2,3,5,8,13]` | 189 |
| self-contained nonadjacent optimum, `[4,7,4,8,7]` | `15` | 261 |
| same, empty input | `0` | 66 |
| same, negative input | `0` | 195 |

Each exact budget succeeds and one step below it reports
`execution_budget` with empty stdout. Existing differential cases also retain
overflow-before-later-bounds ordering, authored origin and operation reference
for computed-source failure, skipped-branch behavior, and loop-budget
interruption. Existing source-body replacement, metadata renaming, independent
definition instances, exact `int64` decoding, and unsupported-whole-tree
rejection tests pass without changed expected counts.

Checkpoint-45 focused differential tests add:

| Stress relationship | Observed result |
| --- | --- |
| two `int64` preparations with values 2 and 1 inside nested binding/conditional structure | selected value `[7]` |
| copied producer sequence consumed after the producer scope ends | `[4,9]` |
| one inner repeat per enclosing traversal occurrence | traversal continues and returns `[1,2,3]` |
| two independently emitted calls to the same `integer-double` definition | `[6,8]` |

For each focused runtime case, the test compares result and successful step
count with `Execute`, runs the exact successful budget, and verifies that one
step below fails with `execution_budget`.

## Representative generated structure

The Fibonacci artifact contains a typed length binding, a native labeled loop,
a native branch, and an inlined recurrence body. The relevant shape is:

```go
v_016_tableLength14_length := int64(len(v_013_create_store_private))
v_017_nextPosition15_bound := v_016_tableLength14_length // binding nextPosition15 -> ...

// loop target tabulation13 -> v_015_tabulation13_loop
v_015_tabulation13_loop:
for {
    if d := r.charge(/* authored origin and resolved path */); d != nil {
        return nil, d
    }
    if v_018_greater_than_condition {
        // definition fibonacci-recurrence is structurally inlined with resolved actual bindings
        {
            // checked reads and addition over the existing table slice
        }
    } else {
        break v_015_tabulation13_loop
    }
}
```

AST-level tests establish the presence of range loops, guarded loops, `if`
statements, and labeled breaks. They inspect type and function declarations and
establish that no frame/cell/flow result model, node function list, scheduler,
runtime reference lookup, or runtime scope lookup is generated. The Fibonacci
artifact has only the foundational helper functions plus typed `run` and
`main`.

## Verification commands

```sh
go test ./... -count=1
go vet ./...
git diff --check
```

The final observed outcomes of these commands are recorded in the checkpoint-45
completion handoff.
