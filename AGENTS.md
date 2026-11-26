# Working on Passe-partout

`pp` is a Go CLI for agents to find and use credentials without receiving their values. Read [SECURITY.md](SECURITY.md) before changing a provider adapter, subprocess invocation, or output path. Use the terminology in [CONTEXT.md](CONTEXT.md). The [ADRs](docs/adr/) record accepted decisions; the [workflow RFC](docs/rfc-0001-agent-workflow.md) is a draft. Write project documentation in English.

## CLI changes

- Start at `cmd/pp/main.go`. Use Cobra for command routing and flags. Keep provider behavior separate from argument parsing.
- Preserve `find`'s [JSON and exit-code contract](docs/adr/0002-readable-secret-references.md). An empty result, an incomplete search, and an authentication failure have different meanings to a caller. Do not forward raw Cobra or provider errors that can echo input.
- Keep providers optional. Discovery uses configured scopes; a command using one provider must not require another to be installed or authenticated.
- Keep discovery metadata-only. A missing field is `FIELD_REQUIRED`, not a reason to read an item or guess `password`.

## Verification

Run `gofmt` on changed Go files, then `go test -v ./...` and `go vet ./...`. Report which behaviors were tested; a package with no test files has only been compiled.

[`cmd/pp/main_test.go`](cmd/pp/main_test.go) exercises the CLI with a temporary configuration and a fake `pass-cli`. Use synthetic fixtures for automated tests, including failures. When changing output handling, put a recognizable fake value in the rejected input or upstream diagnostic and assert it does not appear on **either** output stream.

Do not use a developer's authenticated session for routine verification. If live verification is explicitly authorized, use only the named vault, scope, and operation. For metadata checks, inspect only the required fields; never dump the raw response, request full item content, or create test entries in someone's vault.
