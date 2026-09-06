# Checkpoint 32 execution record

All successful specimens compile through the public CLI and execute with trace.

| Specimen | Inputs | Result | Steps | Relevant operations |
|---|---|---:|---:|---|
| `direct-length-search.txt` | `[1,3,3,3,7,9]`, target `3` | 1 | 157 | one length; initializer `(0,6)`; reads `3,1,0`; no visit/count |
| `empty-search.txt` | `[]`, target `3` | 0 | 26 | one length `0`; one false guard; no transition/read |
| `prepared-source-search.txt` | `[1,1,3,5]`, target `3` | 2 | 132 | one copy (four producer visits) before one length `4`; two reads from copy |
| `count-based-search.txt` | `[1,3,3,3,7,9]`, target `3` | 1 | 178 | count traversal of six; same narrowing intervals |
| `expected-failure.txt` | compile only | `type` | — | computed sequence must be prepared |

The expected failure exits `1`, writes no stdout, and reports `type` locally.

The isolated ordinary `sequence-length-wrapper` test records the same total steps
for sequence sizes 0, 1, 257, and 8192. Full-search tests use operation counts,
not elapsed-time thresholds: one length observation, zero visits, one indexed read
per narrowing update, and at most `floor(log2(n)) + 1` updates for nonempty input.

Example:

```sh
go run ./cmd/describe \
  -source docs/checkpoints/checkpoint-32/direct-length-search.txt \
  -context docs/checkpoints/checkpoint-32/context.json \
  -vocabulary docs/checkpoints/checkpoint-32/vocabulary.json \
  -profile engineering/testdata/profile.json \
  -execute -inputs docs/checkpoints/checkpoint-32/full.inputs.json -trace
```

The evaluator-phase complexity claim starts only after the source sequence is
materialized and excludes parsing, input decoding, compilation, and explicit
sequence production. Copy/distinct preparation costs remain visible and are not
included in the constant-cost length operation.
