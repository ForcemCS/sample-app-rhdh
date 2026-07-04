# CLAUDE.md

Guidance for Claude Code (and other agents) working in this repository.

## What this is

A small **Person CRUD REST API** written in Go. It exists to demonstrate
continuous development with Claude Code on GitHub — the `@claude` and automatic
code-review GitHub Actions in `.github/workflows/` are the point of the repo, so
keep them working. The service was originally a Spring Boot app and was ported to
Go; expect issues/PRs that iterate on the API, tests, or CI.

## Commands

```shell
go run .                                 # start the server on :8080 (override with $PORT)
go test ./...                            # run all tests
go test -race -coverprofile=coverage.out ./...   # what CI runs
go vet ./...                             # static checks (CI runs this too)
gofmt -l .                               # must print nothing; format with `gofmt -w .`
go mod tidy                              # keep go.mod tidy after changing imports

docker build -t sample-app-rhdh .        # multi-stage build -> distroless image
```

CI (`.circleci/config.yml`) runs `go vet` then `go test -race` on `cimg/go:1.24`.
Keep all three (`gofmt`, `go vet`, `go test`) green before committing.

## Architecture

Dependency-free — standard library only (`net/http` with Go 1.22+ method-aware
routing, `log/slog`). Do not add third-party dependencies without a clear reason;
part of this project's value is staying simple and `go run`-able.

```
main.go                          # bootstrap + newRouter() wiring (kept testable)
main_test.go                     # end-to-end lifecycle + health integration tests
internal/domain/person.go        # Person model (camelCase JSON, numeric id)
internal/repository/             # PersonRepository interface + in-memory impl (replaces H2/JPA)
internal/handler/                # HTTP handlers (replaces PersonController) + /actuator/health
loadtest/load-tests-add.js       # k6 load test (POSTs to /api)
```

Layering: `handler` depends on the `repository.PersonRepository` interface, which
depends on `domain`. Keep that direction — handlers must not touch storage
internals, and `domain` must not import the other packages.

## API

| Method | Path | Notes |
| --- | --- | --- |
| `GET` | `/api` | list all (returns `[]`, never `null`) |
| `GET` | `/api/{id}` | `404` when missing (deliberate: the Java version returned 500) |
| `POST` | `/api` | client-supplied `id` is ignored; server assigns it |
| `PUT` | `/api` | upsert by `id` |
| `DELETE` | `/api/{id}` | deleting a missing id is a no-op |
| `GET` | `/actuator/health` | `{"status":"UP"}` |

## Conventions

- Persistence is in-memory and resets on restart; there is no database.
- The repository is concurrency-safe (`sync.RWMutex`) — keep it that way.
- When adding an endpoint: register it in `PersonHandler.Register`, and add both a
  handler slice test (`internal/handler/person_handler_test.go`) and, if it
  affects the request lifecycle, an integration test in `main_test.go`.
- Match existing style: table-free stdlib tests using `httptest`, `slog` for logs,
  JSON via `encoding/json`.
