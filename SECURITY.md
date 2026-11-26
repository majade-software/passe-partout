# Security policy

## What `pp` protects

`pp` is designed to keep credential values out of an agent's context and to leave the user's vault unchanged. Discovery is read-only and uses metadata. A readable reference identifies a location; it is neither a secret value nor authorization to read one. Vault names, item titles, and field names returned by discovery are visible to the model. Use names suitable for disclosure.

The current CLI implements local Proton configuration, metadata discovery, and `pp run` for exact Proton field references. During execution `pp` privately captures the selected field in process memory and passes it in the trusted child's environment. The [execution rules](docs/adr/0001-agent-access-to-secrets.md) are:

- Bind a credential by exact reference. Never supply a plaintext credential in a command-line argument. Reject invalid input without quoting it: once a caller has put a value in `argv`, rejecting it cannot undo that exposure.
- Start the trusted command only after all requested credentials are available. Strip inherited, known provider authentication variables before applying explicit bindings. A failed lookup must never fall back to an inherited credential.
- Do not forward raw provider or child stdout, stderr, exceptions, or traces to the agent, even briefly. Return the exit status and predefined errors. Redaction after streaming is too late.
- Authentication happens directly with the provider. Never ask a user to paste a password, token, or verification code into an agent conversation.

## Trust boundary

The user chooses credentials appropriate for the **code that actually runs**, including workspace edits, scripts, and dependencies. A child given a credential can read it, transmit it, or write it to a file. Suppressing its output does not prevent those actions. Likewise, `pp` cannot stop an agent with independent access to an authenticated provider CLI or a readable login file from bypassing it. `pp` is not a sandbox.

## Reporting a vulnerability

Report privately to the repository maintainers. If GitHub shows **Security → Report a vulnerability**, use it. If no private channel is listed, request one without posting vulnerability details in a public issue.

Include the affected command, `pp` revision, provider CLI version, and expected versus observed behavior. Use dummy credentials and synthetic vault metadata in any reproduction. Do not attach real vault exports, environment dumps, tokens, or unreviewed failure traces. If a real credential was exposed, revoke or rotate it with the provider rather than sending it to the maintainers.
