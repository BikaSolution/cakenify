# Testing Rules

- `testify/require` for checks that must stop the test, `testify/assert` for the rest.
- Mock ports with `go.uber.org/mock` (gomock). Never write a mock by hand.
- Mocks are generated into `mock/` folders by the `//go:generate` line in each `mock/generate.go`.
  Change a port, then run `go generate ./...` and commit the result. `mockgen` is a `tool` in `go.mod`.
- One `gomock.Controller` per subtest, never shared between cases.
- One test file per implementation file: tests for `service.go` go in `service_test.go`. Add
  cases to the existing table, not a new test.
- Table-driven tests for multi-scenario cases, with a `setupMock func(*mock.MockX)` per case.
- Test data lives in the `_test.go` file. No `testdata/` folders or fixture files.
- Handlers are tested with `httptest.NewRecorder` against a mocked `cakenify.Service`.
- The ntfy client is tested against `httptest.NewServer`. Never call a real network host.

## Database tests

`pkg/db/cakenifydb/client_test.go` runs against a real PostgreSQL and skips unless
`CAKENIFY_TEST_DATABASE_URL` is set. CI starts the image pinned in `docker-compose.yml`. To run
them locally:

```sh
docker run -d --rm --name cakenify-test-db -e POSTGRES_PASSWORD=test -e POSTGRES_DB=cakenify_test \
  -p 127.0.0.1:5432:5432 <postgres image from docker-compose.yml>
CAKENIFY_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:5432/cakenify_test?sslmode=disable' \
  go test ./pkg/db/...
docker stop cakenify-test-db
```

A change to `migrate.sql` or `client.go` must run these tests, locally or in CI.

## What to test

- Security behaviour gets a test: another user's row, a missing or wrong CSRF token, a rate
  limit, an ntfy topic that tries to change the path, a token that must not come back to the browser.
- Every limit gets a test that crosses it.
- The scheduler: inject the clock (`Worker.now`), never sleep.

## No Duplicate Tests

- A case is a duplicate if it runs the same code path as an existing case and checks the same thing.
- An existing case misses a field? Add one assert to that case.
- Do not assert values the test set and never changed. They cannot fail.
