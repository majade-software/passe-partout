# Passe-partout (`pp`)

`pp` lets a coding agent find a credential by reference and use it in a trusted command without printing the credential into the agent's conversation. It currently supports **Proton Pass**. SecretOps support is planned.

## Set up `pp` for your agent

Install [Proton Pass CLI](https://protonpass.github.io/pass-cli/) and log in directly with `pass-cli login`. To build `pp` from a checkout, use the Go version specified in `go.mod`:

```sh
go install ./cmd/pp
pp --help
```

Make sure the Go install directory (`GOBIN`, or `$(go env GOPATH)/bin` by default) is on your `PATH`. Tagged builds are published to [GitHub Releases](https://github.com/majade-software/passe-partout/releases) for Linux, macOS, and Windows.

Install the [Passe-partout skill](skills/passe-partout/SKILL.md) and select your coding agent when prompted. The skill teaches the agent how to find references, handle authentication requests, and use credentials with `pp run`.

```sh
npx skills add majade-software/passe-partout --skill passe-partout -g
```

## Agent workflow

1. **You choose the default vault during setup.** This changes local `pp` configuration, not your vault or Proton's settings:

   ```sh
   pp config set -p proton --vault Demo
   ```

2. **The agent finds a reference.** For a task that needs the `api_key` field of the `Stripe` item in `Demo`, the agent runs:

   ```sh
   pp find Stripe --field api_key
   ```

   ```json
   {"refs":["pass://Demo/Stripe/api_key"]}
   ```

   `find` searches item titles using metadata only. Without `--field`, a matching Proton item produces `FIELD_REQUIRED`. Supplying a field selects it; discovery does not verify that it exists. An empty `refs` array without errors means the search completed with no matches.

3. **The agent passes the reference unchanged to a command you trust:**

   ```sh
   pp run --env STRIPE_API_KEY=pass://Demo/Stripe/api_key -- npm test
   ```

   Repeat `--env NAME=REFERENCE` for additional credentials. Quote the entire binding if the reference contains spaces. `pp` resolves all bindings before starting the command. Success is silent; on child failure, `pp` reports `COMMAND_FAILED` and propagates the child's nonzero exit code when available. On `AUTH_REQUIRED`, log in directly with Proton before retrying.

## What the agent can see

References contain readable vault, item, and field identifiers. `pp run` suppresses raw provider and child output, including failure traces. The child **does receive plaintext** in its environment, so choose credentials appropriate for the code it will run, including agent edits and dependencies. `pp` is not a sandbox and cannot prevent direct access through an independently authenticated `pass-cli`. See [SECURITY.md](SECURITY.md).

## Try it without a vault

The [credential-check example](examples/credential-check/README.md) exercises the compiled `pp` against a synthetic provider. It verifies credential injection and output suppression without logging in or accessing a real vault:

```sh
go test -count=1 -v ./cmd/pp -run TestProtonDiscovery/run
```

Run the full integration suite with `go test -v ./...`. CI runs it on Linux, macOS, and Windows.
