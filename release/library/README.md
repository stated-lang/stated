# Maintained library bundle

`vocabulary.json`, `profile.json`, and `definitions/` are one inseparable
bundle. `body_file` paths are relative to this directory and never leave it.
There is no module loader or package manager.

The bundle starts from the latest cumulative checkpoint-42 vocabulary, which
already unifies collection, scalar construction, graph expansion, tabulation,
and nonadjacent behavior. Binary lower-bound adds only the unique checkpoint-32
`halved-value`, `lower-bound-narrowing`, and parameterized scalar
`lower-bound-position` concept identities plus their three ordinary bodies.
The whole lower-bound body is source-defined inside this package and depends on
the packaged length, pair, checked arithmetic, repetition, halving, indexed
read, and narrowing facilities. Existing identities were not concatenated or duplicated. For
common identities, the later bundle variant wins; in particular the current
`sum-contribution` and `inclusion` declarations remain unchanged.

All eleven checkpoint-42 source bodies and the three lower-bound bodies were
copied without changing their controlled-English implementation strategies.
The vocabulary paths are the only relocation edits. `acceptance/corpus.json`
records the origin and strategy commitments of every public example, while
`acceptance/regressions.json` separately records the repair regressions.

The compiler checks JSON shape and uniqueness, sealed operation/participant
frames, phrase restrictions, term/definition identities, result and formal
types, realization bindings, access modes, dependency cycles, grammar, resolved
references, backend support, checked arithmetic, bounds, budgets, and return
ownership. Descriptive `definition` text and the claimed conformance of an
ordinary source body to that prose contract remain trusted rather than proved.
The selected sequence lookup is source-defined linear membership. The profile's
set/hash realization is explicitly deferred and excluded from release examples.
