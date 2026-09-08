---
title: Binary lower-bound
description: Pair-state repetition over a sorted integer sequence.
---

# Binary lower-bound

**Level:** advanced · **Result:** `int64` · **Interface:** context + vocabulary CLI

This source-defined binary search maintains the half-open interval `[first, second)` and returns the first position whose value is not less than the candidate.

<<< ../../release/examples/05-binary-lower-bound/program.ce{txt}

[Download source](/downloads/examples/05-binary-lower-bound/program.ce) · [Download context](/downloads/examples/05-binary-lower-bound/context.json)

The source assumes its reference sequence is sorted; Stated does not validate that precondition. For `[1,3,3,3,7,9]` and candidate `3`, the result is `1`.
