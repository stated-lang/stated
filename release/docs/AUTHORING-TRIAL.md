# Independent authoring trial instructions

This sheet is for a fresh author after release-candidate packaging. Trial tasks
and solutions must be selected independently and are intentionally absent.

## Material supplied to the author

- `release/README.md` and every document under `release/docs/`;
- `release/foundational-operations.json`;
- the complete `release/library/` bundle;
- the ten `release/examples/` specimens;
- the CLI built from `./cmd/describe`.

The author may read those files and use the CLI. They must not inspect Go files
under `engineering/`, historical checkpoint material, tests, or generated
solutions, and must not patch the compiler, vocabulary, profile, or library.
The trial assesses whether this authoring surface is sufficient.

## Submission

For each independently supplied task, submit:

1. one controlled-English source file;
2. one context JSON file declaring every runtime input;
3. runtime JSON cases including at least one boundary;
4. expected result type and value for each case, obtained independently of the compiler;
5. a short statement of intended evaluation order, storage, stopping, and ownership behavior.

Submit source and context as new files outside `release/library/`; do not add
trial answers to the maintained corpus during the trial.

## Verification

The verifier compiles the submission with `release/library/vocabulary.json` and
`release/library/profile.json`, runs the interpreter, emits standalone Go,
builds it in a temporary directory, runs the same cases, and compares expected
types and values plus interpreter/generated step counts. The verifier also
checks that no forbidden internal or historical files were consulted.

A failed or unclear task is evidence about documentation sufficiency. It is not
permission to add syntax, backend features, or hidden hints during the trial.
Record the exact source, diagnostic, documentation question, and whether the
issue is author error, documentation insufficiency, or an unsupported feature.

Passing this later independent trial is a separate release gate. This packaging
task neither starts nor claims that trial.
