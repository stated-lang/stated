---
title: Stable distinct collection
description: Retain the first occurrence of each integer using linear membership.
---

# Stable distinct collection

**Level:** intermediate · **Result:** `sequence<int64>` · **Interface:** project or context CLI

<<< ../../release/examples/04-stable-distinct/program.ce{txt}

[Download source](/downloads/examples/04-stable-distinct/program.ce) · [Download context](/downloads/examples/04-stable-distinct/context.json)

Membership reads the transformed destination accumulated so far. For `[4,7,4,8,7]`, the verified result is `[4,7,8]`.
