---
title: Tabulation
description: Fibonacci and nonadjacent optimum with append-only private tables.
---

# 10. Tabulation

Tabulation copies authored seeds into a fresh table, compares its length before every extension, invokes a compatible source-defined recurrence, and appends the returned integer atomically.

## Complete Fibonacci program

<<< ../examples/projects/fibonacci.ce{txt}

```sh
/tmp/defdesc-build -source website/examples/projects/fibonacci.ce -output /tmp/fibonacci
printf '%s\n' '{"requested":8}' | /tmp/fibonacci
```

The verified result is `[0,1,1,2,3,5,8,13]`. The release spelling uses context ID `length` and has a published exact budget of `189`; this project variant uses `requested` and is verified independently.

The [nonadjacent optimum example](../examples/10-nonadjacent) uses an external read-only problem sequence and returns a scalar observation of the completed table. Supported tabulation is bounded to append-only `int64` tables and known recurrence frames; it is not a generic recurrence protocol.

## Exercise

Run Fibonacci with requested length `2`.

::: details Verified solution
The two seeds already meet the requested length, so the verified result is `[0,1]` and no recurrence activation occurs.
:::

[← Worklists and graphs](./09-worklists-and-graphs) · [Defining reusable vocabulary →](./11-defining-vocabulary)
