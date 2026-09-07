# Checkpoint 39 execution evidence

Run the ordinary public specimen from the repository root:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-39/nonadjacent.txt \
  -context docs/checkpoints/checkpoint-39/context.json \
  -vocabulary docs/checkpoints/checkpoint-39/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-39/ordinary.inputs.json -trace
```

`prepared-source.txt` and `derived-length.txt` are the accepted composed forms.
`overflow.inputs.json` and `bounds.inputs.json` fail without successful CLI
stdout.

## Recorded results

| Input | Completed table |
| --- | --- |
| `[4,7,4,8,7]` | `[0,0,4,7,8,15,15]` |
| `[]` | `[0,0]` |
| `[-4,-1,-7]` | `[0,0,0,0,0]` |
| `[5]` | `[0,0,5]` |
| `[2,1,1,2]` | `[0,0,2,2,3,4]` |
| `[5,5]` | `[0,0,5,5]` |

The ordinary specimen takes 218 steps, has five recurrence invocations, five
extension appends, and six guards. Positions are `2,3,4,5,6`; candidates are
`4,7,8,15,15`; previous comparison operands are `0,4,7,8,15`; comparison
results are `true,true,true,true,false`.

Candidate reads alternate completed-table then problem-input positions
`0,0`, `1,1`, `2,2`, `3,3`, `4,4`. Each is followed by the comparison read at
table positions `1,2,3,4,5`. The final false comparison is followed by the
authored second read of table position 5. Trace assertions connect each
candidate addition activation to its prepared binder, comparison, selected
return, recurrence result binder, and append.

The prepared-source specimen takes 239 steps and invokes the copy definition
once before tabulation storage exists; all five recurrence calls bind the same
prepared source and activation. The derived-length specimen takes 225 steps and
performs one stored input-length observation plus two checked additions before
tabulation.

The `[MaxInt64,0,1]` failure completes two extensions, enters the third
recurrence, and overflows its eager candidate after reading both operands. It
has no third extension append, successful result, or later invocation. Automated
tests also cover reached/guarded bounds, budget interruption during candidate
evaluation and after recurrence completion, skipped-body preflight, cleanup and
subsequent execution, source replacement and restoration, metadata renaming,
formal/binding reordering, role/reference/clause diagnostics, historical frame
non-reinterpretation, fresh enclosing instances, ownership isolation, and a
seeded exhaustive nonadjacent-subset oracle for every short-input prefix.
