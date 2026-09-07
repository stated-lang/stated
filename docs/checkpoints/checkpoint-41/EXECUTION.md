# Checkpoint 41 execution evidence

Run a successful public specimen from the repository root:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-41/nonadjacent-final.txt \
  -context docs/checkpoints/checkpoint-41/context.json \
  -vocabulary docs/checkpoints/checkpoint-41/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-41/nonadjacent.inputs.json -trace
```

Substitute `fibonacci-doubled.txt` with `fibonacci.inputs.json`, or
`position-length.txt` with `position.inputs.json`, for the other approved
descriptions. `zero-extension.txt`, `empty-length.txt`, `empty-entry.txt`, and
`final-overflow.txt` provide the boundary specimens.

## Recorded successful results

| Specimen | Seeds | Requested length | Result | Steps |
| --- | --- | ---: | ---: | ---: |
| Nonadjacent final entry over `[4,7,4,8,7]` | `[0,0]` | 7 | 15 | 219 |
| Fibonacci doubled final entry | `[0,1]` | 8 | 26 | 180 |
| Position-addition completed length | `[10]` | 5 | 5 | 89 |
| Fibonacci final entry, zero extensions | `[10]` | 1 | 10 | 22 |
| Completed length of an empty table | `[]` | 0 | 0 | 15 |

The independently exercised nonadjacent cases over `[]` and
`[-4,-1,-7]` return 0. The ordinary nonadjacent case retains five recurrence
invocations, five extension appends, and six guards, followed by one final read
at position 6 with value 15. Its whole-table checkpoint-39 counterpart remains
`[0,0,4,7,8,15,15]` at 218 steps.

Fibonacci retains six recurrence invocations; its final read is 13 and its one
subsequent ordinary doubling activation returns 26. Position addition has five
loop guard-length observations and one distinct post-exit length observation
returning 5.

## Failure evidence

Running `empty-entry.txt` with `empty.inputs.json` exits with
`execution_bounds`, no successful stdout, and normal store cleanup. Running
`final-overflow.txt` with `overflow.inputs.json` completes a zero-extension
table and then exits with `execution_overflow`, also without successful stdout.

Automated tests additionally cut budgets during seed initialization, after loop
completion, during the observation, and before integer publication. They cover
recurrence failure, whole-tree preflight, cleanup and subsequent execution,
same-store identity and activation provenance, source-body replacement and
restoration, metadata renaming, ambiguity-before-type, scope escape, two
ordinary enclosing instances, trace-on/trace-off charging equivalence, and zero
snapshot construction while tracing is disabled.
