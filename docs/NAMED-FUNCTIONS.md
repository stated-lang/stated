# Source-defined project functions

The public `stated` CLI compiles a complete source document into one callable Go
package. No context JSON, vocabulary modification, dependency list, naming flag,
or entrypoint declaration is needed:

```sh
make build
bin/stated -source examples/08-forward-calls.st -emit-go /tmp/generated.go
```

A complete project with a forward call is:

```text
Define copy-twice as a function.
It accepts an integer sequence named input.
Call copy-values with the input as input, storing the result as first.
Call copy-values with the first as input, storing the result as second.
Return the second.
Define copy-values as a function.
It accepts an integer sequence named input.
Collect the input values in encounter order into a fresh sequence.
Retain every occurrence.
```

This exports `CopyTwice([]int64) ([]int64, error)` and
`CopyValues([]int64) ([]int64, error)`. `CopyTwice` contains two actual Go calls
to `CopyValues`. Every function is independently callable; there is no implicit
`Compute`, main function, or selected entrypoint. Declaration order is retained
in generated output even when a callee is declared later.

## Grammar and scope

The bounded project grammar is:

```text
Define NAME as a function.
It accepts an integer named PARAMETER.
It accepts an integer sequence named PARAMETER.
CALLS
COMPUTATION
```

Zero or more parameter sentences immediately follow the declaration. Each can
also coordinate explicit declarations with `and` (comma lists require a final
`and`; an Oxford comma is optional). `another` requires an earlier item of the
same explicit type in that sentence. The first call or computation statement
starts the body. The next function declaration at a sentence boundary, or end
of document, ends it. Blank lines have no meaning. Neither `It computes the
following result.` nor any other body marker is admitted. Empty bodies, late
parameters, and malformed computation boundaries are errors.

Calls have exactly these forms:

```text
Call CALLEE, storing the result as LOCAL.
Call CALLEE with the ACTUAL as FORMAL, storing the result as LOCAL.
Call CALLEE with the ACTUAL as FORMAL and the ACTUAL as FORMAL, storing the result as LOCAL.
```

Additional bindings use `and`; comma-separated argument lists are not admitted.
The comma before `storing` and the final period are required. Every formal must
be supplied exactly once. Bindings may be written in any order; the resolved
binding list and Go argument order follow the callee's parameter declaration
order. Arguments are immutable references, so binding reordering performs no
computation. There are no argument expressions, nested call expressions,
implicit arguments, overloads, or implicit result names.

Calls execute once each in authored sentence order, before the final
computation. They cannot be inserted inside loops, branches, or after a final
computation. Each local becomes visible only after its call completes. Later
calls and the final computation can use `the LOCAL`. A local cannot reuse a
parameter or earlier local name. Different functions can freely reuse names.
`Return the LOCAL.` or `Return the PARAMETER.` publishes that value; a sequence
publication copies it into fresh storage, including an allocated empty result.

Names are ASCII words with internal hyphens. Source lookup is case-insensitive.
Go exports uppercase the first letter of each hyphen-delimited component and
remove hyphens, preserving other authored letters: `copy-values` becomes
`CopyValues`. Thus `copy-values` and `copyValues` collide and are rejected.
Case-only source duplicates are also rejected. Generated parameters and locals
use private identifiers, preventing source names such as `value`, `errors`,
`copy`, or a callee name from shadowing imports, builtins, or function references.

## Types and supported Go computations

Parameters are `int64` or `sequence<int64>` (`int64` and `[]int64` in Go).
Result types are inferred from resolved computation semantics in dependency
order. All declarations are collected first. Calls require exact argument
types; no sequence/scalar coercions occur. Direct and indirect recursion,
including unused cycles, are rejected with the cycle path at the offending
call. Unknown callees, missing/extra/duplicate bindings, wrong types, duplicate
names, and scope errors have source spans in the original document.

The callable Go backend supports:

- Fresh encounter-order sequence copies retaining all occurrences.
- Encounter-order collections retaining every occurrence or filtering by exact
  integer equality, greater-than, and ordered conjunction. A source can be a
  parameter or a prior sequence call result. Each retained occurrence can be
  replaced by a scalar expression supported by the callable scalar emitter:
  references (including the current occurrence), literals, checked addition,
  and ordinary definitions composed from those operations. The expression runs
  only after retention and completes before insertion. This does not add source
  grammar; the legacy anonymous callable backend retains its prior
  copy/filter/checked-doubling subset.
- Direct sequence or integer publication.
- Scalar literal/reference returns and resolved checked addition, including the
  installed ordinary definition for `the doubled value of ...`, with immutable
  bindings and scalar value scopes.
- Acyclic project calls between these functions, including scalar calls.

The resolver retains the broader existing computation model and its derived
result types. The callable backend rejects unsupported node kinds, types, and
contracts with `backend_unsupported`; it does not approximate them. For example,
aggregation, arbitrary branching, disjunction, distinct collection, worklists,
repetition, pair results, and arithmetic beyond the supported scalar addition
remain outside this callable backend's boundary. In particular, an unsupported
scalar expression is rejected during emission even if the retention condition
would skip it at runtime. Existing vocabulary definitions may be structurally
inlined; project-local functions are emitted as Go calls.

Every generated function returns `(value, error)`. Inputs are preserved;
sequence results never alias inputs or earlier invocation results. Arithmetic
is checked before addition; filtering occurs before a retained value is doubled.
Any call error returns immediately from its caller, without later calls or
partial results. Imports are shared once across the package; no runtime Stated
library is required.

## APIs and compatibility

`engineering.ResolveProject(source, vocabulary, profile)` returns a `Project`
with ordered `ProjectFunction` declarations, source and Go identities, source
origins, ordered typed parameters, inferred results, ordered typed calls,
source-derived dependencies, and final `Composition` bodies. Each call stores a
resolved callee ID, formal-to-actual references, and a typed result binder.
`CompileGoProject(project)` consumes only that resolved structure.

A `Project` instead contains `Legacy` for a document starting with
`The program accepts ...` and using the existing mandatory
`The program computes the following result.` marker. This explicit legacy mode
continues to emit `Compute`. Mixing anonymous and named declarations is rejected.

The older `ParseProjectDocument` and `CompileProject` APIs remain legacy-only
and reject named declarations. `Compile` and the historical `cmd/describe`
context-based workflow report named source as unsupported. `Execute`,
`CompileGo`, and `CompileGoFunction` reject a named function's final composition:
they cannot run it while silently omitting its enclosing calls. Named projects
currently execute through generated Go; no project interpreter is provided.
The release differential acceptance runner remains a single-composition test
surface, not evidence of named-project support.

## Complete examples and verification

- [Independent functions](../examples/07-named-functions.st)
- [Forward calls, filtering, checked errors](../examples/08-forward-calls.st)
- [Scalar calls and inferred integer results](../examples/09-scalar-calls.st)

Run `go test ./cmd/stated -run Named -count=1` to exercise source resolution,
CLI emission, generated-package compilation and execution, function isolation,
freshness, scalar and collection overflow propagation, and diagnostics.
`go test ./...`, `go vet ./...`, and `go run ./release/acceptance` cover the
existing repository gates and legacy semantics.

See the [collection scalar experiment](experiments/callable-collection-scalar/REPORT.md)
for frozen examples, handwritten Go comparisons, generated output and verification.
