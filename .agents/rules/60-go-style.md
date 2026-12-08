# Go Style Rules

## Naming

- No stuttering: `cakenify.Service`, not `cakenify.CakenifyService`.
- Initialisms: `ID`, `URL`, `JSON`, `HTTP`, `CSRF`, not `Id`, `Url`, `Json`.
- Handlers are `(s *Server) handle<Action>`, for example `handleCreateBirthday`.

## Code Style

- Early returns; the golden path stays least nested.
- Prefer `var x T` over `x := T{}` for zero-value declarations.
- Group imports as stdlib / external / internal (`cakenify/...`).
- Use the current stdlib: `for i := range n`, `slices`, `maps`, `sync.WaitGroup.Go`, and Go 1.27
  `new(expr)` for a pointer to a value. No `ptr` helpers.
- `gofmt`, `go vet ./...` and `golangci-lint` (`.golangci.yaml`) clean.

## Data Passing

- Structs passed by value; return pointers only when nil carries meaning (`*Birthday` for "not loaded").
- Return `[]T{}` (empty slice) not `nil` unless `nil` means something.
- `context.Context` is the first parameter of every Service, DB and client method.
- Domain IDs are `uuid.UUID`.
- Build URLs with `url.JoinPath`, never with string joins.
- Inject dependencies through constructors (`core.New(db, notifiers, sessionTTL)`), wired in `cmd/cakenify/main.go`.
- Validate input structs with `validator` tags in `core`, not by hand in handlers.

## Time

- Decide "today" and "10:00" in `CAKENIFY_TIMEZONE` (the worker's location), never in the server's local time.
- Code that depends on the time takes a clock (`now func() time.Time`) so tests can set it.
- Birthdays match on month and day. 29 February fires on 28 February in other years.

## Logging

- `log/slog` only, with key-value pairs: `slog.Error("request failed", "operation", op, "error", err)`.
- Messages are fixed strings. No `fmt.Sprintf` in a message.
- Never log secrets or bodies (`10-security.md`).
