# Checkpoint 33 execution record

All successful specimens below compile and execute through the public
`cmd/describe` CLI with trace enabled.

| Specimen | Result | Steps | Ordinary calls / search observations |
|---|---:|---:|---|
| `batch-search.txt` | `[0,1,4,6]` | 617 | 4 calls; targets `0,3,4,10`; 4 lengths; reads `3,1,0 / 3,1,0 / 3,5,4 / 3,5` |
| `computed-targets.txt` | `[0,1,4,6]` | 641 | 4 doubles before 4 calls; targets `0,2,4,10`; same grouped reads |
| `guarded-search.txt` | `[4,6]` | 303 | 2 calls; 2 lengths; reads `3,5,4 / 3,5` |
| `explicit-preparation.txt` | `[2,4]` | 183 | 1 eager call returning `1`; all 4 comparisons reuse it |
| `empty-input.txt` | `[]` | 4 | no call, length, or read |
| `empty-reference.txt` | `[0,0,0,0]` | 136 | 4 calls and lengths; no indexed read |

`prepared-source-batch.txt` returns `[0,1,4,6]` in 641 steps: one copy producer completes
before the four outer visits; all four searches carry its one returned source
identity/activation, with private search-state activations and no producer rerun.

`expected-failure.txt` exits 1, emits zero stdout bytes, and reports `type`:
the computed distinct sequence must be explicitly prepared before it can be a
parameterized integer-concept source.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-33/batch-search.txt \
  -context docs/checkpoints/checkpoint-33/context.json \
  -vocabulary docs/checkpoints/checkpoint-33/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-33/batch.inputs.json -trace
```

Changing only `direct-full-lower-bound-definition.txt` to the existing
count-initialized source retains `[0,1,4,6]`, removes the 4 length events, and
produces 4 count invocations (24 search-source visits). Restoring the checked-in
direct source recovers the table above.
