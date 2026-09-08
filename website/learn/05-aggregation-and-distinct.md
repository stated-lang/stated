---
title: Counting, summing, and stable distinct collection
description: Aggregation, empty input, duplicates, membership, and transformed destinations.
---

# 5. Counting, summing, and stable distinct collection

Aggregations traverse in encounter order with a private zero-initialized accumulator. Counting contributes `one`; summing contributes the current value with checked addition. Empty traversal returns zero, and duplicates contribute independently.

## Complete program

<<< ../examples/projects/stable-distinct.ce{txt}

```sh
/tmp/defdesc-build -source website/examples/projects/stable-distinct.ce -output /tmp/distinct
printf '%s\n' '{"input":[4,7,4,8,7]}' | /tmp/distinct
```

The verified result is `[4,7,8]`. Linear membership reads the destination already accumulated, so only first occurrences survive. If a transformation clause is present, `the collected sequence` means the transformed values already appended—not a hidden set of original values.

The profile contains a set/hash policy, but its realization is deferred. Use the executable linear sequence policy shown here.

## Exercise

What do stable distinct collection, count, and sum return for an empty sequence?

::: details Verified solution
Stable distinct returns `[]` with type `sequence<int64>`. Count and sum each return `0` with type `int64`.
:::

[← Conditions](./04-conditions) · [Expressions and preparation →](./06-expressions-and-preparation)
