# Checkpoint 3.1 handoff

Status: COMPLETE for one source-defined technical concept. No algorithms execute.
This supplements the historical checkpoint 3 handoff and grammar document.

## Operational source and temporary envelope

`engineering/definitions/linear-membership.txt` contains exactly the existing
standalone membership description, with no wording changes:

> Determine whether the candidate belongs to the input sequence by searching the input sequence in encounter order for a value equal to the candidate. Stop at the first matching value.

The four approved application fixtures, the standalone fixture, and the parser
are unchanged. The operational body is ordinary controlled language. Its temporary
signature lives in the `definitions` section of `engineering/testdata/vocabulary.json`:

```json
{
  "id": "integer-sequence-membership",
  "participants": [
    {"id": "candidate", "forms": ["the candidate"], "type": "int64", "access": "value"},
    {"id": "input", "forms": ["the input sequence"], "type": "sequence<int64>", "access": "read_only"}
  ],
  "result": "boolean",
  "body_file": "../definitions/linear-membership.txt"
}
```

This is signature and file-reference metadata, not a second operational language.
There are no graph literals, sentence templates, or per-definition parser callbacks.
The existing sealed operations remain foundational; new composed definition IDs
are resolved from this registry and require no Go whitelist entry.

## Path from phrase to meaning

The application phrase `using linear search` resolves to the existing lookup
vocabulary entry. That entry now selects a `composed` realization referencing
`integer-sequence-membership`, with explicit bindings `candidate` from `value` and
`input` from `store`. For implicit lookup, the collected-sequence policy declares
the same reference and bindings. An explicit term realization takes precedence;
lookup/storage compatibility is still checked.

`LoadDefinitionSources` reads declared body files relative to the vocabulary
file's directory. The CLI calls it automatically. API clients load sources before
`Compile`; editors/tests can supply prose in `Vocabulary.Sources`. This map cannot
be populated with output graphs through metadata JSON.

The compiler collects signatures, validates all realization bindings, and resolves
all declared bodies through the unchanged parser and resolver. Definition
references encountered in those bodies create dependencies. Depth-first checking
rejects direct and indirect cycles, including unused definitions. Missing IDs,
missing files, malformed bodies, and incompatible bindings produce diagnostics;
none fall back to Go behavior. Compiled-body caching is per compilation and keyed
by declared identity; cache entries come only from parsing the referenced source.

`resolver.membership` no longer contains the `pol.Lookup == "linear"` branch that
constructed a traversal, equality, branch, and local stop. It selects an explicit
realization and delegates composed meaning to the generic instantiator. The
`deferred` case exposes a contract without a body. Hashing remains unimplemented.

## Binding, identities, and provenance

Every formal must be bound exactly once to a named actual participant. Unknown,
missing, duplicated, or incorrectly typed bindings fail. An input sequence and an
internally created collected sequence both provide `sequence<int64>` read-only
traversal capability. Either can satisfy the same read-only formal without a
copy or a different implementation path. A set cannot satisfy it. Definition
bodies cannot update formal sequences: existing update syntax resolves only
locally maintained stores. An enclosing synchronous use keeps the caller's store
alive while the definition examines it.

A new boolean `definition_instance` node records the definition identity, body
file, formal-to-actual bindings, separately recorded requested outcome, contract
status, and the body's commitments and
selected policies. Its child is the resolved source search. Each incorporation
clones that resolved body and freshens all local node, occurrence, store, and
search identities, including nested instances. References, relative-position
constraints, store owners, and stopping targets are rewritten together. Formal
references become caller references; local references retain their relationships.
A definition stop returns only from its own search. Its boolean result feeds the
membership test; the application's branch still stops the enclosing check.

Source spans in the body carry its file path. Node origins retain the use site;
substituted references retain formal-use origins and an actual-binding provenance
chain. Formal type origins point to the definition signature, not to a nonexistent
caller declaration. Body diagnostics identify their source file and spans.

Actual CLI inspection of shared-linear produced these relationships:

* `candidate` binds to caller `occurrence3`; `input` binds read-only to `store1`.
* The source traversal binds `instance5/occurrence1` and compares it with
  `occurrence3`; its order originates in the definition's `in encounter order`.
* Its successful stop targets `instance5/check`; the application stop targets
  `check`. These concrete IDs are inspection artifacts, not stable source names.

## Checked versus trusted

Binding types, access, source resolution, dependencies, and local scope
relationships are checked. Mathematical membership conformance and general
policy/body conformance are **trusted, not proved**. Both the membership and
instance artifacts state that limitation. A well-typed alternative body can
compare the wrong integer; the compiler will faithfully represent that body.

Foundational grammar/operations still supply traversal, exact integer equality,
branching, witness stopping, sequencing, and accumulation. `Term.Definition`
remains explanatory for unmigrated concepts. Hash realization is explicitly
deferred; physical storage, backend realization, resource failure, and all
algorithm execution remain outside this checkpoint.

## Verification and boundary

Before changes, `go test ./... -count=1` passed all four packages. Final commands:

```text
go test ./... -count=1
ok  github.com/stated-lang/stated/cmd/stated-expr   0.420s
ok  github.com/stated-lang/stated/cmd/describe  0.753s
ok  github.com/stated-lang/stated/engineering  1.058s
ok  github.com/stated-lang/stated/language     1.306s

go vet ./...
```

Both final commands exited 0; vet produced no diagnostics. A real CLI run also
exited 0 and emitted the instance/binding/scope relationships above:

```sh
go run ./cmd/describe \
  -source engineering/testdata/shared-linear.txt \
  -context engineering/testdata/two.context.json \
  -vocabulary engineering/testdata/vocabulary.json \
  -profile engineering/testdata/profile.json
```

Focused tests independently assert source-derived structure, fresh identity
renaming, source-body changes, missing bodies, malformed bindings, input/internal
sequence compatibility, two disjoint instance scopes, direct/indirect cycles,
missing and forward dependencies, nested freshening, provenance, and deferred
hash meaning. In the body-change test, only `equal to the candidate` changes to
`equal to the alternate`; the instantiated equality then refers to the separately
bound second integer. This is a mechanical test, not a claim of contract equivalence.

Existing meaningful tests still pass. Their linear-structure expectation now
follows the definition-instance/search wrappers and checks the definition's local
stop; span checks use the correct source file. The initial old shape assertion
failed during migration and passed after that required representation adjustment.

Only the engineering front end, its manifests/tests, the describe CLI/tests, the
new body, and this handoff changed. Checkpoint 1, historical proposals and handoffs,
and all application descriptions remain unchanged. Pre-existing untracked
`.DS_Store` files were preserved and excluded. Work completed within 45 minutes.
The commit containing this handoff records the checkpoint.
