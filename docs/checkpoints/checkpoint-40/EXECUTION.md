# Checkpoint 40 public evidence

All commands are run from the repository root with
`engineering/testdata/profile.json`.

The historical specimen executes successfully:

```sh
go run ./cmd/describe -source docs/checkpoints/checkpoint-40/historical.txt -context docs/checkpoints/checkpoint-40/context-tabulation.json -vocabulary docs/checkpoints/checkpoint-40/vocabulary-historical.json -profile engineering/testdata/profile.json -execute -inputs docs/checkpoints/checkpoint-40/historical.inputs.json
```

It returns `[0,0,4,7,8,15,15]` in 218 steps.

These compile-only commands fail with empty stdout:

```sh
go run ./cmd/describe -source docs/checkpoints/checkpoint-40/ambiguous-scalar.txt -context docs/checkpoints/checkpoint-40/context-scalar.json -vocabulary docs/checkpoints/checkpoint-40/vocabulary-scalar.json -profile engineering/testdata/profile.json
go run ./cmd/describe -source docs/checkpoints/checkpoint-40/ambiguous-recurrence.txt -context docs/checkpoints/checkpoint-40/context-tabulation.json -vocabulary docs/checkpoints/checkpoint-40/vocabulary-recurrence.json -profile engineering/testdata/profile.json
go run ./cmd/describe -source docs/checkpoints/checkpoint-40/incompatible-scalar.txt -context docs/checkpoints/checkpoint-40/context-scalar.json -vocabulary docs/checkpoints/checkpoint-40/vocabulary-incompatible.json -profile engineering/testdata/profile.json
```

The scalar ambiguity is a `reference` diagnostic naming
`checkpoint40-scalar-unary` and `checkpoint40-scalar-sequence`, with both
vocabulary locations. The recurrence ambiguity names
`checkpoint40-historical-recurrence` and
`checkpoint40-external-recurrence`. The unique incompatible scalar is a `type`
diagnostic, distinct from both ambiguity and an unknown phrase.
