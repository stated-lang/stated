# Release examples

Each numbered directory contains one controlled-English `program.ce` and its
required `context.json`. The canonical runtime inputs, independently specified
expected result type/value, source provenance, strategy commitments, and
boundary marker are in `../acceptance/corpus.json`. Fibonacci also includes
`inputs.json` for the quickstart.

Run all examples through interpreter and generated Go with:

```sh
go run ./release/acceptance
```

The runner, rather than copied checkpoint scripts, is the maintained execution
record.
