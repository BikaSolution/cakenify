# Repo Overview

- Go 1.27. One service, `cakenify`, in a ports and adapters layout.
- Keep the existing layout. When unsure how to lay something out, find the closest existing code
  and mirror it.
- Prefer the smallest change that satisfies the request.

## Study the Code Before Changing It

Read the file you will change, its test, and the same layer for a similar feature (birthdays,
notification settings, users). Mirror what is there. Do not add a new pattern when one exists.

## Keep It Flat (KISS)

- Add code to the existing file. Do not create a new file, folder or package for a small feature.
- Split only when a file is unmanageable, not "for later" and not for neatness.

## Layer Boundaries

```sh
cmd/cakenify/                 # Wiring only: config, DB pool, migration, notifiers, scheduler, server. No logic.
internal/cakenify/api/        # HTTP: routes, middleware, handlers, form parsing, rendering
internal/cakenify/core/       # Logic: auth, ownership, validation, digests, the scheduler worker
internal/cakenify/port.go     # Service: the port the api layer calls
internal/cakenify/notify.go   # Notifier: the port each notification channel implements
internal/cakenify/mock/       # Generated mocks. Never edit by hand
pkg/db/cakenifydb/            # DB port, pgx implementation, migrate.sql, generated mocks
pkg/cronjob/, pkg/ntfy/       # Small shared clients with their own ports and errors
web/                          # Templates and static files, embedded by web/embed.go
```

- `api` stays thin: it parses the request, calls `cakenify.Service` and renders. It never runs SQL.
- `core` never imports `net/http` handlers, templates or `web/`.
- Only `core` and `cmd/cakenify` import `pkg/db/cakenifydb`. `api` talks to the database through the Service.
- Every birthday method takes the owner's ID. Lists filter on it in SQL. A single row goes
  through `ownedBirthday` in `core`, which answers `ErrNotFound` for another user's row, so the
  answer does not show that the row exists.
- A new notification channel is one adapter that implements `Notifier`, registered in
  `cmd/cakenify/main.go`. Its config is a JSON object stored per user and checked in the adapter.

## Database

- `pkg/db/cakenifydb/migrate.sql` runs on every start. Every statement must be safe to run again:
  `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`, `ALTER TABLE … ADD COLUMN IF NOT EXISTS`.
- Change the schema only by adding to it. A rename or a drop needs the human's OK and a plan for
  the live data.
- Queries use `$1` placeholders. A query built with `fmt.Sprintf` may only join fixed column
  names or placeholders, with a `#nosec G201` comment that says so.

## Dependencies (CRITICAL)

The direct modules are: `go-playground/validator`, `google/uuid`, `jackc/pgx`, `stretchr/testify`,
`go.uber.org/mock` and `golang.org/x/crypto`. Everything else comes from the stdlib.

- Need another module? Stop and ask the human. A new direct dependency without that OK is a
  **Blocker** in review. Every dependency is attack surface (`10-security.md`).
- No npm, no `package.json`, no bundler, no frontend framework, no CDN links. htmx is vendored in
  `web/static/` and embedded.
- Code copied in from elsewhere: copy only what is used, check its licence allows it, and keep no
  names of private code it came from.
