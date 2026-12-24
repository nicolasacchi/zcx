# CLAUDE.md - zcx

Go CLI for the **Zipchat Backend API**. Dual-audience output (human tables / LLM JSON), built on [`clicore`](https://github.com/nicolasacchi/clicore). Fleet sibling of `pmx`; mirror its idioms. User docs: `README.md`. API reference: the [Zipchat Backend API docs](https://docs.zipchat.ai/installation-and-setup/chat-settings/integrations/backend-api) (append `.md` for markdown; a local copy at `docs/zipchat-backend-api.md` is gitignored, do not commit vendor docs).

**API**: base `https://app.zipchat.ai/api/integrations/backend_api/v1`, `Authorization: Bearer <token>` (`zc-` one chat, `zcu-` user). Rate limit 120 req / 60 s.

## HARD RULES

- **A chat may be live with customers. Never send PATCH, POST, PUT or DELETE to app.zipchat.ai** from tests, scripts or manual runs. GET is fine. zcx has no write verbs; the removed `prompt` verbs fail fast without an API call. Any future write is tested ONLY against `httptest` servers.
- Never print, log or write the token (`ZIPCHAT_API_TOKEN`, `~/.config/zipchat/env`).
- **Fixtures must be synthetic.** Never copy real conversation content into the repo: it contains customer PII. The local cache (`~/.local/share/zcx`) is PII too.
- **Nothing specific to one shop in the code**: order number format, site paths and dates of one shop go in `config.toml` (`[shop]`, `[scope]`), and tests use invented values.
- Tests point the client at `httptest` via `ZCX_BASE_URL` and use temp `XDG_DATA_HOME`/HOME.

## Config resolution (flag > env > file)

Token: `--token` > `ZIPCHAT_API_TOKEN` > `~/.config/zipchat/env` > `~/.config/zcx/config.toml`. Chat: `--chat` > `ZCX_CHAT_ID` > config > auto-detect (exactly one chat). Base URL: `ZCX_BASE_URL`. Data dir: `$XDG_DATA_HOME/zcx` or `~/.local/share/zcx` (dirs 0700, files 0600). Business hours in `config.toml` `[hours]`, default Mon-Fri 09:00-19:00 Europe/Rome. Human times Europe/Rome, API times UTC.

## Output and exit codes

TTY: table. Non-TTY/`--json`/`--jq`: JSON (`--jq` is gjson, not jq). `CLAUDECODE=1`: 100-row cap + a `note:` on stderr, lifted by an explicit `--limit 0`. Exit codes from `clicore/cierrors`: 0 ok, 1 generic/network, 2 auth, 3 validation (400/409/422), 4 not found, 5 rate limited, 6 write refused (`write_locked`), 7 async timeout.

## Write safety

zcx currently has no mutation: the vendor removed the master prompt endpoint (use `zcx rules list`), and `prompt get/pull/diff/push/restore` return a `deprecated_endpoint` error (exit 6) before any request. `--yes` and `--dry-run` are accepted but have no effect today. A new write must go through `clicore/confirm` (`Gate`, `DryRun` at the client chokepoint), be sent exactly once (the client retries GET only; if a read ever needs POST, register `httpclient.WithReadOnlyPOST`), and take a pre-write backup.

## Architecture

```
cmd/zcx/main.go            entry point, version, exit-code dispatch
internal/
  client/                  HTTP client, API methods, models, errors
  commands/                cobra commands, one file per group (root, helpers, sync, stats, prompt, ...)
  config/                  token/chat/base-url resolution, hours.go business hours
  store/                   per-chat cache: conversations/, prompts/, state.json
  syncer/                  incremental sync
  analytics/               KPI computation (stats, escalations)
  redact/ timeparse/ output/
docs/zipchat-backend-api.md   (local vendor copy, gitignored)
```

## Tests

```sh
go test -race ./...
make build && make lint     # must report 0 issues; golangci-lint must be built with the same Go as the toolchain (if it panics: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest)
```

HTTP is tested with `httptest` servers; command e2e tests use `internal/commands/e2e_setup_test.go` (captures requests, resets flags between runs). Synthetic fixtures only.

## Commit checklist

1. `gofmt -w .`
2. `go build ./... && go vet ./...`
3. `go test -race ./...`
