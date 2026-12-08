# Frontend Rules

The UI is server-rendered HTML with htmx. Templates live in `web/templates/`, static files in
`web/static/`, and `web/embed.go` embeds both into the binary.

## Templates

- `layout.html` wraps every full page. A page and the fragments it includes are listed in the
  `pages` map in `internal/cakenify/api/render.go`. An htmx fragment is also listed in `fragments`.
  A new template that is not in those lists fails at start-up.
- Full pages get `pageData` (title, user, CSRF token, error, notice, data). Fragments get their own view struct.
- Handlers turn domain types into view structs (`view.go`). Templates do no work beyond loops,
  conditions and formatting.
- `html/template` only (`10-security.md`).

## Forms and htmx

- Every form that changes state carries the CSRF token: a hidden `csrf_token` field, or the
  `X-CSRF-Token` header that `layout.html` sets on `<body>` for htmx requests.
- A failed htmx request answers with `renderInlineError`, which fits inside the swap target.
- No `hx-on` attributes. htmx compiles them with `new Function`, which needs `unsafe-eval`. Put
  the listener in `web/static/app.js` instead.

## CSP

- No inline `<script>`, `<style>` or `style=` attributes, and no `javascript:` URLs. The CSP blocks them.
- Plain HTML, CSS and a little JS. No npm, no framework, no build step.
- No external scripts, fonts, images or CSS. Everything is served from `/static/`. htmx is vendored as `htmx.min.js`.

## Check it

After a UI change, run the app locally (`README.md`) and use the page: the full page and every
htmx swap, with a narrow window (375px) as well as a wide one.
