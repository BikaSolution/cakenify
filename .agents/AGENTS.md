# Cakenify

> **For AI agents**: Read this file first, then **always consult `.agents/rules/` before writing or modifying any code**. The rules are the authoritative source for how this codebase must be written.

Cakenify is a small, self-hosted birthday reminder app. An admin creates the accounts. Each user
keeps their own list of birthdays and picks how to be told. Every day at 10:00 it sends each user
that day's birthdays, and on Sundays a digest of the week ahead, through ntfy. It runs as a Docker
Compose stack (app, PostgreSQL, `cloudflared`) and is reached only through a Cloudflare tunnel.

Cakenify is free and open source (MIT, see `LICENSE`), made by BikaSolutions.

**Out of scope**: self-registration, a JavaScript build step or framework, a public JSON API,
shared lists between users. Say no to these unless the human asks for them.

## Security and Privacy First (CRITICAL)

**Security and privacy are the biggest concern in this project.** They come before features,
speed and convenience. When in doubt, choose the option that keeps data safer and smaller.

The app is on the internet. Its database holds password hashes, sessions, people's names and
birthdays, and each user's ntfy access token. A mistake leaks someone else's data or lets a
stranger send notifications as a user.

- **Think about security on every change.** Before you write code, ask: what input is untrusted
  here, what secret passes through, what can an attacker reach? Write the answer in the PR.
- **Run a security audit** before every PR, after every dependency change and at least once a
  month: the scanners in the Quick Reference and the `security-auditor` agent.
- **Fix or escalate.** A security finding is never "later". Fix it in the same change, or stop and
  tell the human.
- **Protect personal data.** Collect only what a feature needs, keep it only as long as it needs,
  show it only to its owner, and send it nowhere but the ntfy server in config. No analytics,
  telemetry, trackers or third-party requests.
- The full rules are in `10-security.md`. They override every other rule.

## Non-negotiables

1. **Security and privacy first.** See above and `10-security.md`.
2. **Keep the layout.** Ports and adapters, mirrored from the existing code (`00-repo.md`).
3. **Few dependencies.** The modules in `go.mod` are the set. A new one needs the human's OK.
4. **Logic lives in `core`.** Handlers parse, call the `cakenify.Service` port and render. SQL lives in `pkg/db/cakenifydb`.
5. **Minimal comments** (`70-comments.md`).
6. **Table-driven tests with testify and generated gomock mocks** (`50-testing.md`).
7. **Never exhaust the machine.** Heavy commands run with caps (see Agents below).
8. **Nothing private goes public.** The repo is public: no secrets, tokens, personal emails,
   internal hostnames, or names of other companies, repos or services.

## Quick Reference

| Action | Command |
| --- | --- |
| Test | `go test -race ./...` (database tests need `CAKENIFY_TEST_DATABASE_URL`, see `50-testing.md`) |
| Format | `gofmt -l .` must print nothing |
| Vet | `go vet ./...` |
| Lint | `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` |
| Modules | `go mod verify && go mod tidy -diff` |
| Regenerate mocks | `go generate ./...` |
| Known CVEs | `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` |
| Insecure patterns | `go run github.com/securego/gosec/v2/cmd/gosec@latest -quiet ./...` |
| Check the compose file | `CAKENIFY_DB_PASSWORD=x CLOUDFLARE_TUNNEL_TOKEN=x docker compose --env-file /dev/null config -q` |
| Build the image | `docker build -t cakenify .` |
| Run locally | See "Locally" in `README.md` |

CI (`.github/workflows/ci.yml`) runs all of these on every PR, plus gitleaks, an image scan
(osv-scanner), actionlint and zizmor. `audit.yml` runs the latest scanners monthly and opens an
issue when one fails.

## Layout

```tree
cmd/cakenify/
  main.go, config.go           # Wiring: env config, DB pool + migration, notifiers, scheduler, server
  healthcheck.go               # `cakenify -healthcheck`, for the distroless image's health check
internal/cakenify/
  port.go, types.go, errors.go # Service port, domain types, sentinel errors
  notify.go, ntfynotifier.go   # Notifier port + registry; the ntfy adapter
  api/                         # routes, middleware (auth, CSRF, rate limits, headers), handlers, render
  core/service.go              # Business logic: auth, birthdays, notification settings
  core/worker.go               # 10:00 reminders, Sunday digest and expired-session purge, guarded by scheduler_state
  mock/                        # Generated mocks: Service, Notifier
pkg/
  db/cakenifydb/               # DB port, pgx implementation, migrate.sql (embedded), mocks
  ntfy/                        # Raw ntfy HTTP client
web/                           # templates/ and static/ (htmx, app.js, style.css), embedded by web/embed.go
Dockerfile, docker-compose.yml # Distroless image; app + Postgres + cloudflared, no published ports
```

## How it works

1. `cloudflared` is the only way in. It forwards to `app:8080` on the `edge` network. Postgres
   sits on an internal network that only the app can reach.
2. Every request gets the security headers and a 1 MiB body cap. Pages need a session cookie
   (`requireAuth`), admin pages also need the admin role (`requireAdmin`), and every unsafe method
   needs a CSRF token bound to the session.
3. Handlers call `cakenify.Service`. Every birthday call takes the owner's ID, so a user only ever
   sees their own rows.
4. The worker ticks, and at 10:00 in `CAKENIFY_TIMEZONE` it sends the day's reminders and deletes
   expired sessions. On Sundays it also sends the weekly digest. `scheduler_state` records each
   job's last run, so a restart never sends twice.
5. A notification goes to the user's enabled strategies through the `NotifierRegistry`. Adding a
   channel means one adapter that implements `Notifier`, registered in `cmd/cakenify/main.go`.

## Deploy

There are no releases or tags. The human pulls `main` on the host and runs
`docker compose up -d --build`. `.env` on the host holds the secrets; agents never read or write it.
A PostgreSQL major-version bump needs a dump and restore first (`README.md`, "Backups and Postgres upgrades").

## Rules — Read Before Writing Code

| Rule | When to apply |
| --- | --- |
| `00-repo.md` | Any change: layout, layers, dependencies, schema |
| `10-security.md` | **Always**: secrets, personal data, untrusted input, auth, deploy, CI |
| `20-frontend.md` | Editing `web/` or the render code in `internal/cakenify/api/` |
| `30-errors.md` | Defining or returning errors |
| `50-testing.md` | Writing or updating tests and mocks |
| `60-go-style.md` | All Go code: naming, data passing, logging |
| `70-comments.md` | Writing any comment: keep them rare and short |
| `80-code-review.md` | Reviewing a change: how findings are graded |

## Agentic Coding Structure

`.agents/` is the single source of truth: `rules/`, `skills/` (`create-pr`), `agents/`
(`convention-reviewer`, `security-auditor`).

| Symlink | Points to |
| --- | --- |
| `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` | `.agents/AGENTS.md` |
| `.claude/rules`, `.claude/skills`, `.claude/agents` | `../.agents/rules`, `../.agents/skills`, `../.agents/agents` |

Edit the target, never the link. Keep them symlinks: a copy drifts. If a copy or checkout turns
them into plain files, check they match their target, then restore the links.

### Subagents

- Subagents are allowed. Run **at most two at a time**, and only for independent work.
- A subagent gets the same rules. `convention-reviewer` and `security-auditor` spawn none.
- Do not run the same work yourself while a subagent does it.

### Machine safety

The developer's machine runs their editor too. A runaway command can take it down.

- On Linux, run long or heavy commands (scanners, `docker build`, a large test run) in their own
  cgroup, so an overflow kills only that command:
  `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 <command>`.
- Ask the human before you run anything that can use more than 4 GB or run for more than 10 minutes.
- If a command is killed (exit 137 or 143), stop. Find the cause before you run it again.
