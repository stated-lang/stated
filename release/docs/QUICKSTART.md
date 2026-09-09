# CLI quickstart

For source-declared named projects through the public `stated` CLI, see the
[named-function guide](../../docs/NAMED-FUNCTIONS.md). The context-based
`describe` workflow and single-composition backend below remain separate.

## Requirements

Use Go 1.24 or newer. The repository's `go.mod` declares `go 1.24`; the release
workflow was exercised with `go1.24.3 darwin/arm64`. No
third-party Go modules or nonstandard runtime libraries are required.

Run all commands from the repository root. These commands use only maintained
release paths.

1. Build the CLI:

   ```sh
   go build -o /tmp/stated-v01 ./cmd/describe
   ```

2. Execute Fibonacci through the interpreter:

   ```sh
   /tmp/stated-v01 -source release/examples/09-fibonacci/program.ce -context release/examples/09-fibonacci/context.json -vocabulary release/library/vocabulary.json -profile release/library/profile.json -execute -inputs release/examples/09-fibonacci/inputs.json
   ```

   The JSON result has `result_type` `sequence<int64>`, result
   `[0,1,1,2,3,5,8,13]`, and `steps` `189`.

3. Emit a standalone Go program:

   ```sh
   /tmp/stated-v01 -source release/examples/09-fibonacci/program.ce -context release/examples/09-fibonacci/context.json -vocabulary release/library/vocabulary.json -profile release/library/profile.json -emit-go /tmp/stated-fibonacci.go
   ```

4. Build and run it with runtime inputs on standard input:

   ```sh
   go build -o /tmp/stated-fibonacci /tmp/stated-fibonacci.go
   printf '%s\n' '{"length":8}' | /tmp/stated-fibonacci
   ```

   Generated programs are self-contained. They accept one exact JSON object on
   stdin, optionally accept `-steps N`, write one JSON result to stdout on
   success, and write one JSON diagnostic to stderr with a nonzero exit on
   failure.

5. Run all ten original release examples and the separately counted repair
   regressions through both engines:

   ```sh
   go run ./release/acceptance
   ```

The inspection-only CLI mode omits `-execute`, `-inputs`, and `-emit-go` and
prints the resolved composition. `-trace` is interpreter-only and is valid only
with `-execute`. The interpreter defaults to 100000 semantic steps; set a
positive limit with `-steps N`.
