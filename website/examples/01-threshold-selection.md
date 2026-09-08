---
title: Threshold selection
description: Filter an integer sequence in encounter order.
---

# Threshold selection

**Level:** beginner · **Result:** `sequence<int64>` · **Interface:** context + vocabulary CLI

This complete release program retains values strictly greater than a threshold. Equality is rejected; duplicates and encounter order are preserved.

<<< ../../release/examples/01-threshold-selection/program.ce{txt}

[Download source](/downloads/examples/01-threshold-selection/program.ce) · [Download context](/downloads/examples/01-threshold-selection/context.json)

For `{"input":[4,7,4,8,7],"threshold":4}`, the verified result is `[7,8,7]`. See [Selecting and transforming values](../learn/03-selecting-and-transforming).
