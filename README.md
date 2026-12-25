# zcx

Go CLI for the **Zipchat Backend API** (Zipchat is an AI shopping and support assistant for e-commerce). Single binary, dual-audience output: tables for humans on a TTY, clean JSON for pipes and LLM agents. Built on [`clicore`](https://github.com/nicolasacchi/clicore), a fleet sibling of `pmx`, `ddx`, `gx`.

zcx is read-only. The vendor removed the master prompt endpoint: an agent's instructions are its rules, read with `zcx rules list`. The `prompt get/pull/diff/push/restore` verbs fail fast (exit 6) without calling the API.

## Install

```sh
make install     # go install -> $GOBIN / ~/go/bin/zcx
make build       # ./bin/zcx
```

## Authentication and configuration

Resolution order (flag > env > file):

| Setting | Order |
|---------|-------|
| Token (`zc-` one chat, `zcu-` user) | `--token` > `ZIPCHAT_API_TOKEN` > `~/.config/zipchat/env` (`ZIPCHAT_API_TOKEN=...`) > `~/.config/zcx/config.toml` |
| Chat id | `--chat` > `ZCX_CHAT_ID` > `config.toml` (`chat_id`) > auto-detected when `GET /chats` returns exactly one chat |
| Base URL | `ZCX_BASE_URL` > `config.toml` (`base_url`) > `https://app.zipchat.ai/api/integrations/backend_api/v1` |
| Data dir | `$XDG_DATA_HOME/zcx` or `~/.local/share/zcx` (one subdir per chat) |

The token is never printed (masked in `config show`/`doctor`). Run `zcx config doctor` to check the setup.

Optional `~/.config/zcx/config.toml`:

```toml
chat_id = 12345

[scope]                      # default scope for stats/escalations (optional)
host = "www.example-shop.com"          # only conversations started on this host
live_since = "2026-01-15T08:00:00Z"    # floor applied by --live

[shop]                       # what is specific to your shop (optional)
order_pattern = '\bORD-\d{6}\b'        # Go regexp; used by stats and by export --mask-orders

[[shop.start_pages]]         # landing page classes; first match wins, tried before the built-in ones
type = "help-pages"
prefixes = ["/shipping", "/returns"]

[[shop.start_pages]]
type = "pdp"
suffixes = [".html"]

[hours]                      # business hours; default Mon-Fri 09:00-19:00 Europe/Rome
timezone = "Europe/Rome"
mon = ["09:00-19:00"]
sat = ["09:00-13:00", "14:00-18:00"]   # several intervals per day allowed
sun = []                               # explicitly closed
holidays = ["2026-11-01"]              # closed all day
```

As soon as one weekday key is present, only the listed days are open. All human-facing times are Europe/Rome; the API speaks UTC.

Built-in start page classes: `home` (`/`), `pdp` (`/products/`, `/product/`), `cart`, `checkout`, `thank-you`, `account`, `search`, `help-pages` (`/help`, `/faq`, `/contact`), `blog`; everything else is `other`. A rule may use one of these names or a new one. Without `order_pattern`, `customer_typed_order_number` is `null` in `zcx stats` and `--mask-orders` is refused, so order numbers never stay unmasked by surprise.

## Global flags

`--chat`, `--token`, `--json`, `--jq <gjson path>`, `--limit N` (0 = unbounded), `--offline` (no network calls: `stats`, `escalations`, `export transcripts` and `prompt history` work from the local cache, `config doctor` skips the API checks, commands that need the API fail), `-q/--quiet`, `-v/--verbose` (URLs redacted), `--yes`/`--confirm`, `--dry-run`.

## Commands

```sh
zcx chats list                                   # discover chat ids
zcx config show                                  # resolved config, token masked
zcx config doctor                                # token source, chat id, reachability, rate-limit headers, data dir perms

zcx conversations list --since 7d --all          # also --updated-since; newest activity first
zcx conversations get 123456                     # all message pages
zcx users list [--show-pii]                      # emails masked unless --show-pii
zcx tools list ; zcx tools get <id>              # custom tools
zcx variables list                               # names and has_value only, never values
zcx rules list                                   # the agent's instructions (rules), with the shared length budget

zcx sync [--full] [--concurrency N]              # incremental local cache (parallel fetch, default 4, max 8)
zcx stats --from 2026-02-01 --to 2026-02-07      # KPIs for a date range
zcx stats --as-of 2026-02-05 --live --offline    # reproducible past snapshot
zcx escalations --waiting                        # escalated, no operator reply yet
zcx export transcripts --from 7d --format jsonl --out t.jsonl
zcx audit                                        # rules length vs max, tools, variables, rating and lead coverage

zcx prompt history                               # local backups of earlier prompts (get/pull/diff/push/restore are removed: exit 6)
zcx version
```

Notes:

- `stats` / `escalations` / `export transcripts` run an incremental sync first unless `--offline`; `--strict-sync` makes a failing pre-sync fatal instead of falling back to cached data.
- `stats` and `escalations` scope: `--channel` (default `chat,ai_search`, instagram excluded), `--host` (default `[scope] host` from config.toml, empty = every host; `--host '*'` overrides the config), `--live` (only conversations created at or after `[scope] live_since`; refused when it is not configured). `--from/--to` accept Rome local dates/times, RFC3339 or relative values like `7d`; a bare `--to`/`--as-of` date includes that whole Rome day.
- Message roles: customer = `user`; bot = `assistant` without `manual_reply`; operator = `assistant` with `manual_reply`.
- `--as-of` ignores messages and escalation/resolution timestamps after the instant. Zipchat stores only the LAST escalation time, so a conversation re-escalated after `--as-of` loses its earlier escalation (counted in `escalations_unknown_as_of`, warned on stderr).
- `export transcripts` redacts emails, phones, codice fiscale, IBAN, card numbers and addresses (best effort) by default; `--mask-orders` also masks order numbers (needs `[shop] order_pattern`); `--raw` disables redaction and warns on stderr. `--out` writes mode 0600.

## Output modes

- TTY: table. Pipe, `--json` or `--jq`: JSON.
- `--jq` uses **gjson** syntax, not jq (`#.id`, `#.{a:A}`).
- `CLAUDECODE=1` (agent mode): JSON plus a 100-row cap with a `note:` on stderr; `--limit 0` for all.
- `conversations list` reads one page (50 rows) by default and says on stderr when more exist, as does `--limit N` when it cuts the list; `--all` or `--limit 0` returns every conversation.
- Progress goes to stderr.

## Exit codes (clicore canonical)

| Code | Meaning |
|------|---------|
| 0 | success |
| 1 | generic / network |
| 2 | auth failed / forbidden (401, 403, missing token) |
| 3 | validation (400, 409, 422, bad args) |
| 4 | not found (404) |
| 5 | rate limited (429) |
| 6 | refused: `write_locked` (a write without `--yes`) or `deprecated_endpoint` (removed `prompt` verbs) |
| 7 | async timeout |

## Local cache and PII warning

`zcx sync` stores full conversations (all messages), `state.json` and prompt backups under `<data dir>/<chat id>/` (`conversations/`, `prompts/`). **The cache contains customer PII** (names, emails, phones, free-text messages). Directories are 0700, files 0600, writes are atomic. Do not copy the cache into repositories, tickets or chats; use `export transcripts` (redacted) for sharing.

Sync takes the union of conversations from `updated_at_since` and `last_message_at_since` (5 minute overlap from the stored high-water marks), fetches details only when new or changed, and honors `X-RateLimit-Remaining/Reset`. `--full` ignores the marks.

Details are downloaded by a worker pool: `--concurrency N` (default 4, clamped to 1..8; `sync_concurrency = N` in `~/.config/zcx/config.toml` sets it for `sync` and for the automatic pre-sync of `stats`/`escalations`/`export`; the flag wins). The API allows 120 requests/minute per token; the client reserves a quota slot before every request, so parallel workers never exceed the window, and when only 3 requests are left all workers wait for `X-RateLimit-Reset` (a "rate limit nearly exhausted" line on stderr). A 429 is retried for GET only; High-water marks advance only when every conversation was fetched and saved; Ctrl-C stops the workers and leaves the marks untouched. If several fetches fail, the error of the lowest conversation id is reported.

## Rate limits

120 requests / 60 s per credential (`X-RateLimit-Limit/Remaining/Reset`); 429 when exceeded (exit 5). Clean 429/5xx on reads are retried.

## What the API cannot do

No attributed sales or revenue, no knowledge base access, no dashboard metrics (CSAT dashboards, usage charts). Stats are computed locally from conversations. Variable values are never returned. zcx writes nothing; the API documents writes (rules, custom tools, variables, replies) that zcx does not implement. See the [Backend API documentation](https://docs.zipchat.ai/developers-and-integrations/backend-api).

## Development

```sh
make build && make test && make lint
```

See `CLAUDE.md` for conventions.
