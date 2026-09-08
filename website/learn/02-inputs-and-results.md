---
title: Inputs and results
description: Declare project inputs and understand Stated’s JSON process boundary.
---

# 2. Inputs and results

The project preamble is the smallest Stated interface. It declares every runtime input before a single computation boundary. Today it supports only `integer` and `integer sequence` declarations.

## Complete program

<<< ../examples/projects/filter-double.ce{txt}

This joined declaration is equivalent to three separate `The program accepts ….` sentences. Every item is mandatory and keeps authored binding order. `another integer` is legal because an explicit integer appeared earlier in this same list; it creates a fresh value and does not mean equal or unequal.

Build it and run it:

```sh
/tmp/defdesc-build -source website/examples/projects/filter-double.ce -output /tmp/filter-double
printf '%s\n' '{"input":[1,4,7,4],"threshold":3,"other-threshold":2}' | /tmp/filter-double
```

The result is a `sequence<int64>` containing `[8,14,8]`. Runtime JSON must be one exact object: every key once, no unknown key, no fraction or `null`, and no trailing JSON. Inputs remain read-only across execution.

Project names use ASCII letters and internal hyphens. A declaration named `limit` becomes the source reference `the limit` and the JSON key `"limit"`. Names are case-insensitive in source, while JSON keys use the declared lowercase ID.

## Exercise

Rewrite the joined preamble as three separate declarations without changing the computation or result.

::: details Verified solution
```txt
The program accepts an integer sequence named input.
The program accepts an integer named threshold.
The program accepts an integer named other-threshold.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold and it is greater than the other-threshold. Replace each retained value with the doubled value of that value before appending it.
```
The verification suite compiles this form and checks the same `[8,14,8]` result.
:::

[← Your first program](./01-first-program) · [Selecting and transforming values →](./03-selecting-and-transforming)
