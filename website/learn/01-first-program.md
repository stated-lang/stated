---
title: Your first Stated program
description: Build and run Stated’s numeric Hello, world.
---

# 1. Your first program

Stated has no string literals and no text-printing operation, so its “Hello, world” is a numeric identity program: copy an input sequence into a fresh result sequence.

## Prerequisites

Install Go 1.24 or newer and clone this repository. Run every command below from its root.

## Save the complete program

Create `copy.ce` with exactly this source:

<<< ../examples/projects/copy.ce{txt}

## Build the compiler and your program

```sh
go build -o /tmp/defdesc-build ./cmd/defdesc-build
/tmp/defdesc-build -source copy.ce -output /tmp/stated-copy
```

`defdesc-build` uses the maintained vocabulary embedded in the compiler. The resulting executable is standalone.

## Run it

```sh
printf '%s\n' '{"input":[3,1,3]}' | /tmp/stated-copy
```

The result is:

```json
{"result_type":"sequence<int64>","result":[3,1,3],"steps":13}
```

`result_type` makes the wire type explicit. `result` is the copied sequence. `steps` is deterministic semantic work, not elapsed time or machine instructions.

## Exercise

Run the same program with an empty input. What value and type should it return?

::: details Verified solution
```sh
printf '%s\n' '{"input":[]}' | /tmp/stated-copy
```

The result value is `[]` and the type remains `sequence<int64>`. Empty traversal performs no occurrence activity, but the exact step count is verified by the site’s example tests.
:::

[Download `copy.ce`](/downloads/projects/copy.ce) · [Download input](/downloads/projects/copy.input.json)

[Continue: Inputs and results →](./02-inputs-and-results)
