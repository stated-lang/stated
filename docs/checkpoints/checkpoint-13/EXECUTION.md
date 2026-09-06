# Checkpoint 13 execution specimens

Run from the repository root with the checkpoint-13 vocabulary and the existing
checkpoint-5 profile.

```sh
go run ./cmd/describe -source checkpoint-13/shared-sequence.txt -context checkpoint-13/context.json -vocabulary checkpoint-13/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs checkpoint-13/inputs.json -trace
go run ./cmd/describe -source checkpoint-13/two-scalars.txt -context checkpoint-13/context.json -vocabulary checkpoint-13/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs checkpoint-13/inputs.json -trace
go run ./cmd/describe -source checkpoint-13/integer-then-sequence.txt -context checkpoint-13/context.json -vocabulary checkpoint-13/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs checkpoint-13/selection.inputs.json -trace
go run ./cmd/describe -source checkpoint-13/prepared-search.txt -context checkpoint-13/search.context.json -vocabulary checkpoint-13/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs checkpoint-13/search-7.inputs.json -trace
go run ./cmd/describe -source checkpoint-13/ordered-overflow.txt -context checkpoint-13/context.json -vocabulary checkpoint-13/vocabulary.json -profile engineering/testdata/profile.json -execute -inputs checkpoint-13/overflow.inputs.json -trace
```

Observed on 2026-09-06:

| specimen | result | selected outer producer order |
| --- | --- | --- |
| shared sequence | `[9]` | distinct, count |
| two scalar consumers | `[12]` | distinct, count, sum |
| integer then sequence | `9` | count, selection |
| prepared search, candidate 7 | `true`; compared `4, 7` | copy |
| prepared search, candidate 8 | `false`; compared `4, 7, 4` | copy |
| ordered overflow | `execution_overflow`; exit 1; 0 stdout bytes | copy, then failing sum; no final collection |

The trace names are `stable-integer-collection`, `integer-count`,
`integer-sum`, `integer-selection`, and `integer-sequence-copy`. Nested
membership activations inside distinct construction were excluded from the
selected outer order. Sequence `result_bind` events identified the returned
sources/activations (for example, the shared-sequence run bound the sequence
from activation 35); every later visit to that result carried the same source
activation. Activation numbers are trace-local and are not stable identifiers.
