---
title: State and search
description: Scalar/pair accumulation, repetition, stopping policies, and binary lower-bound.
---

# 8. State and search

Sequential accumulation walks a source with an `int64` or pair state. An ordinary transition receives the current occurrence and old state, computes a replacement, and updates atomically only after success.

## Complete program

<<< ../examples/projects/prepared-lower-bound.ce{txt}

The lower-bound program uses pair state `[low, high)`. Before each update, its guard checks whether `high > low`. The source-defined narrowing transition calculates a checked midpoint, reads the sorted sequence, and returns a fresh pair. When the guard becomes false, the first component is the insertion position.

```sh
printf '%s\n' '{"reference":[1,3,3,3,7,9],"candidate":10}' | /tmp/lower-bound
```

The result is `6`, one past the last element. Exactly one stopping policy is required for repetition: the supported pre-update guard or a supported post-update stop. The transition frame determines whether an external sequence and parameter are required.

This implementation is binary lower-bound, not a generic search protocol. Sorted input is an author responsibility.

## Exercise

Predict results for candidates `0` and `3` against `[1,3,3,3,7,9]`.

::: details Verified solution
Candidate `0` returns `0`; candidate `3` returns the first equal position, `1`.
:::

[← Composition and library](./07-composition-and-library) · [Worklists and graphs →](./09-worklists-and-graphs)
