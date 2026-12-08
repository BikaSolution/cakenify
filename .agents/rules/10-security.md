# Security and Privacy (CRITICAL)

Security and privacy are the biggest concern in this project. This rule overrides every other
rule. When a feature and a security or privacy rule conflict, the rule wins, and you tell the human.

## Public repo

The repo is public. Before every commit, check the staged diff for secrets, tokens, private keys,
personal emails, internal hostnames and names of other companies, repos or services. Commits use
the GitHub noreply address. Examples use `example.com` and made-up names.

## Restrictions

You have NO PERMISSION to access, read, modify, or reference:

- Any `.env` files (`.env`, `.env.local`, `.env.production`, etc.). `.env.example` holds no values and is fine.
- Secrets or sensitive configuration data: database passwords, the tunnel token, ntfy tokens, session IDs.
- The live database or its dumps.

Never suggest reading these files for any purpose.

## Privacy

The app holds personal data: usernames, the names and birthdays of people who never signed up,
ntfy topics and tokens, and (in memory) client IPs for rate limits.

- **Collect the least.** A new field of personal data needs a reason in the PR and the human's OK.
- **Keep it no longer than needed.** The worker deletes expired sessions daily. Deleting a user
  deletes their sessions, birthdays and settings (`ON DELETE CASCADE`). The rate limiters forget
  a key once its window passes. Keep all three.
- **Show it only to its owner.** No page, error or log shows one user's data to another.
- **Send it nowhere else.** Personal data leaves the host only in a notification to the ntfy server
  in config. No analytics, telemetry, trackers, external fonts or scripts, or other third-party
  calls, from the server or the browser.
- **No personal data in the repo.** Tests, examples and screenshots use made-up people.

## Accounts and sessions

- Passwords are hashed with bcrypt. Login always runs bcrypt, against a dummy hash for an unknown
  user, so timing does not show which usernames exist. Keep it that way.
- Login gives one generic error for a wrong user or a wrong password.
- Sessions live in the database and expire (`CAKENIFY_SESSION_TTL`). The cookie is `HttpOnly`,
  `SameSite=Lax` and `Secure` unless `CAKENIFY_SECURE_COOKIES=false` (local plain HTTP only).
  Logout deletes the session row and clears the cookie with the same flags.
- No self-registration. Only an admin creates users. The first-boot admin comes from
  `CAKENIFY_ADMIN_*` and only while the `users` table is empty.

## Every request

- **Auth.** Every page except `/login` and `/healthz` goes through `requireAuth`. Admin pages also go through `requireAdmin`.
- **Ownership.** A user sees and changes only their own birthdays and settings. The owner ID
  comes from the session, never from the request.
- **CSRF.** Every unsafe method needs the session-bound HMAC token, from the form field or the
  `X-CSRF-Token` header that `layout.html` sets for htmx. Never exempt a route.
- **Rate limits.** Login is limited per IP and per username, and test notifications per user.
  The client IP comes from `CF-Connecting-IP` and nothing else. That is safe only while
  `cloudflared` is the only way in, so never add `ports:` to `docker-compose.yml`.
- **Bounded input.** Request bodies are capped at 1 MiB (`maxRequestBodyBytes`). Keep a cap on
  anything new that reads input or loops over it.
- **Server limits.** Keep the `http.Server` timeouts and the header cap in `cmd/cakenify/main.go`.
- **Headers.** Every response carries the headers in `api/headers.go`: a CSP with `'self'` only
  and no `unsafe-inline` or `unsafe-eval`, `nosniff`, `X-Frame-Options: DENY`, a referrer policy,
  a permissions policy, HSTS when cookies are secure, and `no-store` on pages. Do not loosen them.

## Untrusted text

- HTML comes only from `html/template`. Never `text/template` for HTML, and never cast user data
  to `template.HTML`, `template.JS` or `template.URL`.
- Error text to the client is generic or written by us. The detail goes to the log (`30-errors.md`).

## Notifications

- The ntfy server URL comes from config (`CAKENIFY_NTFY_BASE_URL`), never from the user.
- A topic must match `topicPattern` (letters, digits, `-`, `_`, at most 64), so it cannot change the request path.
- A user's ntfy token is never sent back to the browser, never logged and never put in an error.
  A blank token field keeps the saved one.
- Outbound HTTP clients have a timeout. A response body is read with a cap, or not at all.

## Logging

- `log/slog` key-value pairs. Log the method, path, operation and error.
- Never log headers, cookies, query strings, form values, request or response bodies, passwords,
  tokens or session IDs. A secret in a log is a **Blocker** in review.

## Deploy

- `docker-compose.yml`: every container runs non-root with a read-only root filesystem, no
  capabilities, `no-new-privileges`, and memory, CPU, process and log limits. Postgres sits on an
  internal network with no internet. No `ports:`.
- The image is distroless, pinned by digest, and runs as uid 65532. `.dockerignore` keeps secrets,
  data and docs out of the build context.
- Base images are pinned by digest; Dependabot bumps them.
- Secrets reach the containers only from `.env` on the host. Never bake them into the image or a committed file.

## CI and supply chain

- Pin every GitHub Action to a full commit SHA with the version in a comment. Dependabot bumps them.
- Workflows start with `permissions: {}` and grant the least each job needs.
- Pass `${{ }}` values to `run:` through `env:`, never inline.
- `actions/checkout` with `persist-credentials: false`.
- Pin tool versions in `ci.yml`. `audit.yml` is the exception: a monthly scanner must be current.
- Merge Dependabot's security PRs first.

## Security audits

Run an audit before every PR, after every change to `go.mod`, `internal/cakenify/api`,
`Dockerfile`, `docker-compose.yml` or `.github/`, and at least once a month.

1. `govulncheck` and `gosec` (commands in `AGENTS.md`). Fix every finding, or record why it does
   not apply with a `#nosec` comment that names the reason.
2. The `security-auditor` agent (`.agents/agents/security-auditor.md`) over the diff, or over the
   whole repo for the monthly audit.

Report the result to the human: what was checked, what was found, what was fixed.
