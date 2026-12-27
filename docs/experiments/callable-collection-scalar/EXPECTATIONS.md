# Frozen experiment: named callable collection scalar expressions

Baseline: `d377e21ae822899e0a1d5bd9462eb202acde26d5`.
Before compiler edits, freeze two source documents and their commitments:

- `quadruple.st`: one increasing-position traversal, all occurrences, two checked additions per retained value, inner before outer, one append only after both succeed. Preserve order and duplicates; allocate a non-nil fresh empty sequence; never modify input. Positive and negative overflow at either addition return nil/error, not a prefix. In particular MaxInt64/2 and MinInt64/2 reach and fail the second addition.
- `shift.st`: one increasing-position traversal; exact strict threshold comparison before one checked addition of current occurrence and offset; one append only after success. A skipped MinInt64 occurrence with offset -1 must not fail; a retained MaxInt64 with offset +1 must fail. Preserve order, duplicates, fresh result and no partial publication.

Neither requires new language grammar or vocabulary. Compare against the existing single-composition interpreter (same function body and actuals, no project calls for these two cases), independent handwritten checked Go reference, and inspect the generated loop/guard/append structure separately. Repeated emissions must match byte for byte. No function-name recognition; renaming and changed definition bodies must preserve their declared semantics. Unsupported scalar nodes must still fail even if dynamically skipped. The original legacy callable path and standalone interpreter/backend gates must stay intact.
