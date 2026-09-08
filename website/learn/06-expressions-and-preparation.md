---
title: Expressions and preparation
description: Checked arithmetic, indexing, construction, scope, and explicit compute-once preparation.
---

# 6. Expressions and preparation

Stated scalar expressions include visible integer references, `one`, checked addition/subtraction/division, lengths, indexed reads, pair construction, and pair projections. There is no zero literal; maintained programs construct zero as `one - one` using checked subtraction.

## Complete program

<<< ../examples/projects/prepared-lower-bound.ce{txt}

```sh
/tmp/defdesc-build -source website/examples/projects/prepared-lower-bound.ce -output /tmp/lower-bound
printf '%s\n' '{"reference":[1,3,3,3,7,9],"candidate":3}' | /tmp/lower-bound
```

The result is `1`. `First compute` evaluates the length exactly once and publishes `that computed value`; later textual expressions would otherwise evaluate independently. Preparations are ordered and visible only after declaration inside their containing computation.

Sequence expressions can use an existing sequence, a compatible sequence concept, a checked nested-row selection, an empty sequence, or `the sequence consisting of … values`. Constructed elements are evaluated and appended left to right. Pair results cannot be prepared.

Indexed reads evaluate their position once and require `0 <= position < length`. Addition, subtraction, and division are checked; division truncates toward zero and rejects zero divisors and `MinInt64 / -1`.

## Exercise

Run lower-bound with an empty reference and candidate `3`.

::: details Verified solution
The initial pair is `[0,0]`, the pre-update guard is false, and the result is position `0`.
:::

[← Aggregation and distinct](./05-aggregation-and-distinct) · [Composition and the library →](./07-composition-and-library)
