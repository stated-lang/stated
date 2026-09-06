# Checkpoint 16: per-occurrence scalar transformation

Collection production may end with `Replace each retained value with SCALAR before appending it.` The phrase `that value` denotes the original current occurrence. Retention is evaluated first against that original occurrence; only a retained occurrence evaluates the transformation. The returned integer is bound locally for one append, and traversal advances only after that append completes.

The bounded `SCALAR` grammar is available only in scalar-return bodies and this transformation clause:

- a visible `int64` reference;
- a declared unary integer concept with an `int64 -> int64` realization, applied to another scalar expression;
- `the sum of SCALAR and SCALAR using checked addition`.

Operands evaluate left to right exactly once. Checked addition is foundational: it produces a value directly and uses the same signed-int64 overflow check as accumulator updates. Integer literals, scalar references, checked addition, accumulator creation/update, and integer return are the foundational scalar operations. No hidden collection, traversal, multiplication, wrapping arithmetic, or concept-name dispatch is involved.

Without a transformation clause, collection lowering and runtime cost are unchanged. With absence-from-destination retention, membership tests the original candidate against previously appended transformed values. Thus `[1,1,2]` retained by absence and doubled produces `[2,2]`.

The approved vocabulary can declare `the doubled value of` and `the quadrupled value of` as unary integer concepts. Their behavior comes solely from ordinary source bodies: doubling uses checked addition, while quadrupling applies the doubling concept twice. Replacing the doubling source body with identity consequently changes both direct and nested callers without changing their identities, signatures, vocabulary, or call sites.

