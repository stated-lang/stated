# Stated examples

These self-contained `.st` programs demonstrate the subset supported by
Stated's readable Go emitter.

| Example | Demonstrates |
| --- | --- |
| `01-copy.st` | A named fresh sequence-copy function |
| `02-filter.st` | A named filter and parameters coordinated with `and` |
| `03-ordered-conjunction.st` | Ordered comparisons and an Oxford-comma parameter list |
| `04-filter-and-double.st` | A named filter followed by checked doubling |
| `05-conjunction-and-double.st` | Ordered conjunction and a comma list without the Oxford comma |
| `06-renamed-inputs.st` | Source-derived function names and hyphenated parameters |

From the repository root, print the generated Go for any example:

```sh
make stated INPUT=examples/01-copy.st
make stated INPUT=examples/05-conjunction-and-double.st
```

The command prints the input program, a divider, and then its generated Go.

The generated source defines `package generated` and derives each exported Go
function name from its Stated declaration. These examples intentionally do not
use `Compute`, a runtime, or an executable wrapper.

Source-defined named projects are covered by:

- [`07-named-functions.st`](07-named-functions.st): two independently callable functions without body markers.
- [`08-forward-calls.st`](08-forward-calls.st): forward calls, sequence result bindings, filtering, and checked doubling.
- [`09-scalar-calls.st`](09-scalar-calls.st): repeated scalar calls with inferred integer results and propagated errors.

See the [named-function guide](../docs/NAMED-FUNCTIONS.md) for the exact call grammar and backend limits.

Additional callable collection transformations (including nested checked addition
without a filter) are in the [collection scalar experiment](../docs/experiments/callable-collection-scalar/REPORT.md).
