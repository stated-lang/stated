---
title: Selecting and transforming values
description: Learn encounter order, filtering, checked doubling, and destination semantics.
---

# 3. Selecting and transforming values

Collection traverses positions from first to last and binds `that value` once for each occurrence. The retention condition runs before the optional transformation.

## Complete program

<<< ../examples/projects/filter-double.ce{txt}

```sh
printf '%s\n' '{"input":[1,4,7,4],"threshold":3,"other-threshold":2}' | /tmp/filter-double
```

`1` is rejected. Each `4` and the `7` pass both ordered lower-bound checks and are doubled independently. The fresh destination therefore becomes `[8,14,8]` in encounter order.

Doubling is not a magical built-in attached to its English name. The installed vocabulary binds `doubled value` to the ordinary definition `integer-double`, whose body adds its input to itself using checked addition. Overflow is a runtime failure. A rejected occurrence is not transformed, so an overflowing value in a skipped branch is harmless.

## Exercise

Use the same source with `{"input":[-3,-2,0,5],"threshold":-3,"other-threshold":-2}`. Predict the result before running it.

::: details Verified solution
The retained values are `0` and `5`; `-3` and `-2` fail a strict lower bound. The verified result is `[0,10]`.
:::

[← Inputs and results](./02-inputs-and-results) · [Conditions →](./04-conditions)
