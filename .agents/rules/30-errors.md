# Error Handling Rules

## Sentinels

Define sentinels in the package's `errors.go`, prefixed with the package name:

```go
// internal/cakenify/errors.go
var ErrNotFound = errors.New("cakenify: not found")
```

`pkg/db/cakenifydb`, `pkg/ntfy` and `pkg/cronjob` have their own `errors.go` in the same style.

## Wrapping

- `errors.Join(sentinel, err)`, sentinel first. Callers classify with `errors.Is`.
- Never discard the underlying error.
- An error that leaves `core` carries a `cakenify` sentinel. Turn a `cakenifydb` error into one
  (`cakenifydb.ErrNotFound` becomes `cakenify.ErrNotFound`, anything unexpected `cakenify.ErrInternal`).

## HTTP

- Handlers answer a Service error with `s.renderError(w, r, operation, err)`. It logs the detail
  and maps the sentinel to a status with `errorStatus` in `api/render.go`.
- A new sentinel that the api can see gets a case in `errorStatus`. Without one it answers 500.
- The client sees a generic message, or one we wrote for them (a form field error). Never send
  `err.Error()` from the database, the network or another package.
- `panic` only in `main` and in start-up code such as template parsing.
