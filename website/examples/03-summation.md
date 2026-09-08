---
title: Checked summation
description: Sum every occurrence with a zero-initialized private accumulator.
---

# Checked summation

**Level:** beginner · **Result:** `int64` · **Interface:** project or context CLI

<<< ../../release/examples/03-summation/program.ce{txt}

[Download source](/downloads/examples/03-summation/program.ce) · [Download context](/downloads/examples/03-summation/context.json)

Duplicates contribute independently. Empty input returns `0`; checked overflow fails without publishing a partial result.
