---
title: Conditions
description: Ordered and/or coordination, short circuit, outer If, and grouping limits.
---

# 4. Conditions

Stated conditions are ordered computations. `and` stops at the first false child; inclusive `or` stops at the first true child. Skipped children do not execute or consume semantic steps, but the compiler still parses, resolves, type-checks, and backend-checks the whole tree.

## Complete program

<<< ../examples/projects/conditional.ce{txt}

```sh
/tmp/defdesc-build -source website/examples/projects/conditional.ce -output /tmp/conditional
printf '%s\n' '{"input":[4,7,4],"lower":7,"upper":7}' | /tmp/conditional
```

The comparison is false because the values are equal, so the `Otherwise` branch copies `[4,7,4]`. Exactly one branch executes; both branches must have the same result type.

Two-item forms use `A and B` or `A or B`. Three-item forms may use `A, B and C` or `A, B, and C`, with `it` required by retention-condition grammar. The maintained [three-condition regression source](/downloads/regressions/task-1-three-conditions/program.ce) is the executable specimen. Mixed connectors are rejected because the language has no Boolean grouping syntax or connector precedence. A comma list requires a final connector in documented syntax; see [Known parser issue](../status#known-parser-issue).

## Exercise

Change `lower` to `8` and `upper` to `7`. Which branch runs and what is the result?

::: details Verified solution
The comparison is true, so the `If` branch runs. No input value is greater than `8`, so the result is `[]`.
:::

[← Selecting and transforming](./03-selecting-and-transforming) · [Counting, summing, and distinct collection →](./05-aggregation-and-distinct)
