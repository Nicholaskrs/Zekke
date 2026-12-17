# Workflow: add an endpoint to an existing module

Work bottom-up so each step compiles. Use the nearest existing endpoint of the
same kind as your template (e.g. `FilterUser` for a paged admin list,
`GetUserProfile` for an authenticated read, `DeleteUser` for a privileged
mutation).

## 1. Repository (only if new queries are needed)

- Reads → `modules/<m>/repository/<m>_read.go`; writes →
  `<m>_write.go`. Only this module's tables (see AGENTS.md rule 2).
- Return `helpers.Wrap(err)`; filter `deleted_at IS NULL`; filters go in
  `repository/dto.go`.
- If the data belongs to another module, don't add a query here — call that
  module's service in step 2.

## 2. Service

1. In `svc/<m>_interface.go` (or `<m>_admin_interface.go`): add the method to
   the interface with a doc comment, plus `XxxIn` (first field
   `Trace *logtrace.LogTrace`) and `XxxOut` (embeds `dto.BaseOut`).
2. In `svc/<m>.go`: implement it following the service shape in
   [conventions.md](../conventions.md#services):
   `resp := &XxxOut{}` → validate input → (admin) privilege check → repo work in
   a transaction if writing → `resp.Success = true`.
3. If the interface is mocked (`test/mocks/generate.go`), run
   `go generate ./test/mocks`.

### Admin endpoints that need a new privilege

1. Add `PV<Action> = "<Action>"` to `modules/<m>/permission/constant.go`.
2. Add the same string to the `privileges` list in `core/database/seeder.go`
   so `seed` creates it and grants it to the SuperUser group.
3. Check it at the top of the service method with
   `i.PermissionAdminService.HasPrivilege` (snippet in conventions.md).

## 3. API DTOs

- `api/public/api_<m>.go` or `api/admin/api_<m>.go`: `<Action>Req` with
  `json` + `binding` tags, `<Action>Resp` with `json` tags (snake_case).
- Paged: embed `api.PaginateRequest` / `api.PaginationMeta`.
- New entity view: struct + `ParseX`/`ParseXs` in `def_<m>.go`.

## 4. Handler

Add a method to `handler.go` (public) or `admin_handler.go` (admin), copying
the standard handler order from conventions.md: response → trace → bind →
ctx with `constants.TransactionTimeOut` → read caller from context → call
service → `Success == false` → map → `ReturnResponse(..., http.StatusOK, ...)`.
Give it a one-line doc comment (`// DeleteUser used to delete user.`).

## 5. Route

In `modules/<m>/router.go`, register it inside the right `SetRouterXxx`:

- Public authenticated → `SetRouterAuthenticated`.
- Admin read → the main group in `SetRouterAuthenticatedAdmin`.
- Admin action that changes accounts or permissions → the `privileged` group
  (it runs `RequireActiveAdmin`).
- Internal (API key) → `SetRouterInternal`.
- Unauthenticated credential routes take `credentialGuards...` (rate limit).

If you add a new route group, also check `server/router/routes_test.go`, which
asserts the access boundaries.

## 6. Tests and checks

- Add a table-driven test in `test/service/<m>_service_test.go` (see
  [writing-tests.md](writing-tests.md)): success, each validation failure,
  not-found, no-privilege, and any security-relevant case.
- `go build ./... && go vet ./... && go test ./test/service -run <TestName>`.

## Checklist

- [ ] Booleans compared explicitly (`== false` / `== true`)
- [ ] Repo touches only its own module's tables
- [ ] Service returns `*Out` with `BaseOut`; errors via `HandleErr`
- [ ] New errors created with `helpers.Err`, never `errors.New` / `fmt.Errorf`
- [ ] Transaction: `defer Rollback`, explicit `Commit`
- [ ] Privilege constant + seeder entry + `HasPrivilege` check (admin)
- [ ] Secrets removed from `trace.Request`
- [ ] Mocks regenerated if a mocked interface changed
- [ ] Tests added and passing
