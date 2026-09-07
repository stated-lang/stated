# Controlled-English compiler PoC v0.1 release candidate

This directory is the maintained authoring and execution surface. Historical
checkpoint directories remain engineering records; release files do not load
anything from them or from `testdata`.

The package contains:

- [`docs/LANGUAGE.md`](docs/LANGUAGE.md): implemented authoring grammar and semantics;
- [`foundational-operations.json`](foundational-operations.json): sealed operation frames;
- [`library/vocabulary.json`](library/vocabulary.json), [`library/profile.json`](library/profile.json), and [`library/definitions`](library/definitions): the one maintained bundle;
- [`docs/QUICKSTART.md`](docs/QUICKSTART.md): copyable CLI and generated-Go workflow;
- [`docs/SUPPORT.md`](docs/SUPPORT.md): separate language, interpreter, backend, and acceptance coverage;
- [`examples`](examples): ten runnable descriptions and contexts;
- [`acceptance/corpus.json`](acceptance/corpus.json): runtime inputs, independent expected values, provenance, and strategy commitments;
- [`regressions`](regressions) and [`acceptance/regressions.json`](acceptance/regressions.json): separately counted implementation repairs for the frozen blockers;
- [`acceptance/main.go`](acceptance/main.go): the reproducible differential runner;
- [`docs/AUTHORING-TRIAL.md`](docs/AUTHORING-TRIAL.md): instructions for a later independent trial.

From the repository root, run the unchanged ten-example corpus and the
separately reported repair regressions with:

```sh
go run ./release/acceptance
```

This is a release candidate, not the v0.1 release decision. Packaging is
complete only when the command above and the repository gates pass. A later
independent authoring trial must also pass before anyone declares v0.1 ready.
