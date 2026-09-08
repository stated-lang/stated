---
title: Stated examples
description: Complete downloadable Stated programs, grouped from fundamentals through graphs and tabulation.
---

# Examples

Every displayed program below is included directly from its maintained source file. The downloadable copy is generated from that same file during the build, and verification compares it byte-for-byte before compilation and execution.

## Fundamentals

1. [Threshold selection](./01-threshold-selection) — stable filtering.
2. [Checked scalar transformation](./02-scalar-transformation) — filter, then double.
3. [Checked summation](./03-summation) — aggregate every occurrence.
4. [Stable distinct collection](./04-stable-distinct) — linear membership in the collected prefix.

## State and search

5. [Binary lower-bound](./05-binary-lower-bound) — pair state and guarded repetition.

## Worklists and graphs

6. [FIFO graph worklist](./06-fifo-graph) — admission-time discovery.
7. [LIFO graph worklist](./07-lifo-graph) — stack order, not recursive DFS.
8. [Target stop](./08-target-stop) — stop after append and before expansion.

## Tabulation

9. [Fibonacci](./09-fibonacci) — a source-defined recurrence.
10. [Nonadjacent optimum](./10-nonadjacent) — dynamic programming with external input.

Repair-regression compositions are documented in [the coverage inventory](../coverage) and verified separately rather than being relabeled as release examples.
