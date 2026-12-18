# AGENTS.md

Guidance for AI coding agents (and humans) working in this repository. Read this
first. It is tool-agnostic plain Markdown; the deeper guides live in
[`docs/agents/`](docs/agents/).

Zekke is a Go 1.26 HTTP service (Gin + GORM, MySQL or PostgreSQL). Go module
name: `template-go` — every import starts with `template-go/...`.

## Commands

```sh
go build ./...                                  # compile everything
go vet ./...                                    # static checks
go test ./server/... ./base/... ./util/config ./api   # fast tests, no Docker
go test ./test/service                          # service tests (needs Docker: PostgreSQL Testcontainer)
go test -short ./...                            # everything except the slow MySQL test
go generate ./test/mocks                        # regenerate mocks after changing a mocked interface
go run main.go migrate seed                     # create tables and seed data
```

Run `gofmt` on every file you touch. Before finishing a change, build, vet, and
run the tests that cover it.

## Rules that apply to every change

These are house rules. Follow them even where common Go style differs.

1. **Compare booleans explicitly.** Write `if ok == false`, `if exists == true`,
   `errors.Is(err, x) == true`, `for rows.Next() == true` — in every condition,
   including tests and each side of `&&`/`||`. Never `!x` or a bare `x`.
   *Why:* a leading `!` is easy to miss when reading. Do not "simplify" these, and
   if a linter is added, disable its bool-comparison rule rather than the code.
2. **A module owns its tables.** A module's repository reads and writes only its
   own module's tables. To get or change another module's data, call that
   module's **service** (e.g. the user module calls `PermissionAdminService`).
   Never add a method to the wrong repository as a shortcut, even for atomicity —
   raise cross-module transaction needs with the maintainer instead.
3. **Services never return `error`.** They return `*XxxOut` embedding
   `dto.BaseOut` (`Success`, `ErrorMessage`, `ErrorCode` = HTTP status). Expected
   failures set message + code; unexpected errors go through `helpers.HandleErr`.
4. **Repositories wrap every error** with `helpers.Wrap(err)` and contain no
   business logic.
5. **Create errors with `helpers.Err`.** A new error is
   `helpers.Err("message")` (use `helpers.Err(fmt.Sprintf(...))` for a formatted
   message); an error from elsewhere is wrapped with `helpers.Wrap(err)`. Do not
   use `errors.New` or `fmt.Errorf`. *Why:* every error is then a
   `*helpers.AppErr`, so errors look and unwrap the same way across the codebase.
   The only exception is the `core/telemetry/logger` package, which cannot
   import `base/helpers` because that would create an import cycle.
6. **Writes run in a transaction:** `NewXxxRepositoryWrite(ctx)` →
   `defer repo.Rollback(ctx)` → work → `repo.Commit(ctx)`. Reads use
   `NewXxxRepositoryRead(ctx)`.
7. **Time is UTC:** use `helpers.TimeNow()`, never `time.Now()` in app code.
8. **Never leak internals to clients.** Error responses carry a short, safe
   message; details go to the log. Remove secrets (passwords, tokens) from
   `trace.Request` before it can be logged.
9. **Comments explain *why*,** not what. Every interface method and exported
   function gets a doc comment.
10. **Follow the existing pattern** of the nearest similar code. `modules/user/` is
   the reference module; copy its shape rather than inventing a new one.
11. **Service tests check every table, like a human reviewer would.** Seed once
   per test and run cases in order (no re-seeding per case); take IDs from what
   the seed helpers return, never literals; keep the `t.Run` body free of
   case-specific `if`s; and in every case check every table the service
   touches, directly or not. Details and reasons:
   [`docs/agents/workflows/writing-tests.md`](docs/agents/workflows/writing-tests.md).

## Where things go

| Path | Holds |
| --- | --- |
| `modules/<name>/` | One domain: `router.go`, `handler.go` / `admin_handler.go`, `svc/`, `repository/`, `permission/` |
| `api/public/`, `api/admin/` | Request/response DTOs (`api_<name>.go`) and view structs + `ParseX` mappers (`def_<name>.go`) |
| `api/` | Response, validation, and pagination helpers shared by handlers |
| `base/` | Cross-cutting code with no domain: `dto`, `constants`, `helpers`, `auth` (JWT) |
| `data/model/` | GORM models (one file per table group) |
| `core/` | Infrastructure: database engines + migration + seeder, telemetry, DI (`dependencies.go`) |
| `server/` | Middleware and route-group registration (public / admin / internal) |
| `util/` | Config loading, log trace, storage, Firebase |
| `test/` | Service tests, fixtures, generated mocks |

## Deeper guides

Read the one that matches your task:

- [`docs/agents/architecture.md`](docs/agents/architecture.md) — layers, request flow, module anatomy, auth and route groups.
- [`docs/agents/conventions.md`](docs/agents/conventions.md) — naming, error handling, logging, database, API, testing, and commit conventions.
- [`docs/agents/workflows/new-module.md`](docs/agents/workflows/new-module.md) — add a new domain module end to end.
- [`docs/agents/workflows/new-endpoint.md`](docs/agents/workflows/new-endpoint.md) — add an endpoint to an existing module (incl. admin privileges).
- [`docs/agents/workflows/new-model.md`](docs/agents/workflows/new-model.md) — add a table/model and its repository methods.
- [`docs/agents/workflows/writing-tests.md`](docs/agents/workflows/writing-tests.md) — service tests, fixtures, and mocks.

## Commits

`type: subject`, mostly `feat:` or `fix:`. Keep one logical change per commit.
Never commit `config.env`.
