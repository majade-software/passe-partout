---
name: passe-partout
description: Use pp to discover Proton Pass credential references and run trusted commands that need selected credentials without displaying secret values.
---

Use `pp` for credential discovery and injection. The user needs the `pp` and `pass-cli` binaries installed and an authenticated Proton session. Only configure a vault the user selected: `pp config set -p proton --vault VAULT`.

1. Run `pp find QUERY -p proton`. Parse its JSON object. Exit `0` means complete, `1` incomplete or failed, and `2` partial. Use only exact entries in `refs` that match the task. On `FIELD_REQUIRED`, repeat with `--field FIELD` if the intended field is known; otherwise ask for the **name**, never the value.
2. Use the selected reference unchanged: `pp run --env 'APP_KEY=pass://Demo/Example/api_key' -- trusted-command`. Replace the example reference with an actual result. Repeat `--env` for additional credentials. The user must trust the command, its dependencies, and workspace edits with those credentials.
3. Success is silent. On `COMMAND_FAILED`, report the exit status. Never rerun outside `pp` to reveal a failure trace. On `AUTH_REQUIRED`, ask the user to log in directly with Proton, then retry after confirmation.

Never read a credential into the conversation, argv, logs, or a file. Do not call provider read commands directly, dump the environment, substitute shell output for a reference, or ask for a token. `pp` does not create or edit vault items.
