# Conventions

How code in this repository is written. When something here and the code
disagree, follow the code and flag the mismatch.

## Style

- **Explicit boolean comparisons everywhere** — `if out.Success == false`,
  `if isExists == true`, `if errors.Is(err, gorm.ErrRecordNotFound) == true`,
  `for rows.Next() == true`. Never `!x` or bare `x` in a condition.
- `gofmt` formatting; imports in one block with stdlib and `template-go/...`
  together, third-party in a second block.
- Constructor arguments are often one per line:

  ```go
  func NewUserService(
  	UserStorage user.UserStorage,
  	Config config.Config,
  ) UserService {
  ```

- Short `// Step description.` comments inside longer functions
  (`// Validate password`, `// Call service.`, `// Send response`) are normal here.
  Longer comments explain *why* (security, concurrency, timing).

## Naming

| Thing | Pattern | Example |
| --- | --- | --- |
| Service interface | `<Name>Service` / `<Name>AdminService` | `UserService`, `PermissionAdminService` |
| Service impl | `<Name>ServiceImpl` (exported fields) | `UserServiceImpl` |
| Service constructor | `New<Name>Service(...) <Name>Service` (returns the interface) | `NewUserAdminService` |
| Service I/O | `<Method>In` / `<Method>Out` | `LoginUserIn`, `LoginUserOut` |
| Storage / repos | `<Name>Storage`, `<Name>RepositoryRead`, `<Name>RepositoryWrite` | `UserStorage` |
| Handler | `<Name>Handler`, `<Name>AdminHandler`, `New...` constructors | `UserAdminHandler` |
| Request/response DTO | `<Action>Req` / `<Action>Resp` | `FilterUserReq`, `FilterUserResp` |
| Privilege constant | `PV<Action>` = `"<Action>"` | `PVDeleteUser = "DeleteUser"` |
| Receivers | `i` service, `r` read repo, `w` write repo, `u` storage, `handler` handler, `q` test query | |
| Repository filter | `Filter<Thing>` struct in `repository/dto.go` embedding `dto.PaginateIn` | `FilterUser` |

Repository method verbs: `Find...` (one row, `gorm.ErrRecordNotFound` if absent),
`Check...Exists` (returns `bool`), `Filter...` + `Filter...Count` (paged list +
total), `Create...` / `Insert...`, `Update...`, `Delete...`, `Lock...`
(`SELECT ... FOR UPDATE`).

## Services

Shape of every service method:

```go
func (i *UserServiceImpl) GetUser(ctx context.Context, paramIn *GetUserIn) *GetUserOut {
	resp := &GetUserOut{}
	userRepo := i.UserStorage.NewUserRepositoryRead(ctx)

	usr, err := userRepo.FindUserByID(paramIn.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == true {
			resp.ErrorMessage = "user not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "GetUser(): failed to FindUserByID")
		return resp
	}

	resp.Success = true
	resp.User = usr
	return resp
}
```

- Signature: `(ctx context.Context, paramIn *XxxIn) *XxxOut`. Every `XxxIn` has
  `Trace *logtrace.LogTrace` as its first field; every `XxxOut` embeds
  `dto.BaseOut`.
- Start with `resp := &XxxOut{}`, return `resp` on every path, set
  `resp.Success = true` only at the very end.
- **Expected failure** (not found, validation, forbidden, conflict): set
  `resp.ErrorMessage` (short, client-safe, lowercase) and `resp.ErrorCode` (an
  `http.Status...` constant), then return. Reuse the code this module already
  returns for the same kind of failure. House policy: **duplicates ("already
  exists", "already assigned") are 400 Bad Request**, not 409 or 422. A service
  never returns 422; that code is reserved for request-binding validation (below).
- **Unexpected error**: `helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Method(): what failed")`.
  It maps context cancel/timeout to 499/504, `sql.ErrNoRows` to 404, else 500,
  and logs. The message format is always `"MethodName(): failed to <action>"`.
- Validate required inputs at the top (`if paramIn.UserID == 0 { ... 400 }`).
- Normalize case-insensitive identifiers before use:
  `strings.ToLower(strings.TrimSpace(...))`.
- When calling another service, check its `Success == false` and forward its
  `ErrorMessage` / `ErrorCode`.
- Admin service methods take `UserAdminId`/`AdminUserId` and
  `AdminPrivilegeGroup` in their `In`, and check the privilege first:

  ```go
  hasPrivilegeOut := i.PermissionAdminService.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
  	Trace:          paramIn.Trace,
  	PrivilegeGroup: paramIn.AdminPrivilegeGroup,
  	Privilege:      permission.PVDeleteUser,
  })
  if hasPrivilegeOut.Success == false {
  	resp.ErrorMessage = hasPrivilegeOut.ErrorMessage
  	resp.ErrorCode = hasPrivilegeOut.ErrorCode
  	return resp
  }
  if hasPrivilegeOut.IsAllowed == false {
  	resp.ErrorMessage = "User has no privilege"
  	resp.ErrorCode = http.StatusForbidden
  	return resp
  }
  ```

- The interface file documents each method with a doc comment; `In`/`Out`
  structs sit right below the interface in the same file.

## Errors

- **Always create errors with `helpers.Err`.** Never use `errors.New` or
  `fmt.Errorf`.

  ```go
  return helpers.Err("unknown command")                         // fixed message
  return helpers.Err(fmt.Sprintf("unknown command: %s", cmd))   // formatted message
  ```

- `helpers.Wrap(err)`: wrap any error coming out of GORM or a library.
  `errors.Is` / `errors.As` keep working through `Unwrap`.
- Because every error is a `*helpers.AppErr`, compare and inspect errors with
  `errors.Is` / `errors.As`, never by matching message strings.
- The one exception is `core/telemetry/logger`. `base/helpers` imports that
  package, so it cannot import `base/helpers` back without an import cycle.
- Don't add context while wrapping (no `fmt.Errorf("doing x: %w", err)`). If
  the caller needs to know what failed, log it where the error is handled. In
  services that's the `HandleErr` message (`"Method(): failed to <action>"`).
- This applies to tests too (`helpers.Err("db down")` in a fake).
- Errors are not returned from services (see above) and not formatted into
  client responses.

## Repositories and database

- `storage.go` holds the `*gorm.DB`. `NewXxxRepositoryRead(ctx)` uses
  `db.WithContext(ctx)`; `NewXxxRepositoryWrite(ctx)` calls `.Begin()` and embeds
  a Read repo bound to the same transaction, so reads inside a write see its
  changes.
- Write repos own `Commit(ctx)` (returns wrapped error) and `Rollback(ctx)`, both
  wrapped in a trace span. The caller always does:

  ```go
  repo := i.UserStorage.NewUserRepositoryWrite(ctx)
  defer repo.Rollback(ctx)
  // ... writes ...
  if err := repo.Commit(ctx); err != nil { helpers.HandleErr(...); return resp }
  ```

  Use a Write repo when a read must be consistent with a write (e.g. login reads
  the user and inserts a refresh token).
- Every query returns `helpers.Wrap(err)` on failure.
- Always filter soft-deleted rows: `.Where("deleted_at IS NULL")`.
- Case-insensitive lookups: `Where("LOWER(username) = LOWER(?)", username)`.
- LIKE with user input: `Where("code LIKE ?", helpers.EscapeLike(prefix)+"%")`.
- Only `?` placeholders — never build SQL by string concatenation.
- Paging: `Offset(filter.GetOffset()).Limit(filter.Limit)`; share filter
  conditions between `FilterX` and `FilterXCount` with a private
  `applyFilterX(filter, query) *gorm.DB`.
- Row-level locks for consume-once data: `Clauses(clause.Locking{Strength: "UPDATE"})`.
- Idempotent inserts: `Clauses(clause.OnConflict{DoNothing: true})`.
- SQL must run on both MySQL and PostgreSQL.

## Models (`data/model/`)

- Explicit `gorm` tags with `column:` and `type:`; `primaryKey` on `ID uint`.
- A `TableName()` method on every model.
- Timestamps: embed `Timestamp *Timestamp \`gorm:"embedded"\`` (`created_ts`,
  `last_updated_ts`), set both from `helpers.TimeNow()` on create.
- Soft delete: `DeletedAt *time.Time \`gorm:"column:deleted_at"\``.
- Public identifiers are UUIDs in `ExternalID` (`uuid.New().String()`); numeric
  IDs stay internal.
- Store secrets hashed: passwords with `helpers.HashPassword`, tokens with
  `helpers.HashToken`.

## Handlers and API

Every handler follows this order:

```go
func (handler *UserAdminHandler) FilterUser(c *gin.Context) {
	response := &adminApi.FilterUserResp{}
	trace := logtrace.GetLogTrace(c)
	request := adminApi.FilterUserReq{}
	if err := c.ShouldBind(&request); err != nil {
		api.ReturnBindError(c, "filter user", constants.MethodNull, &request, err, trace.TraceId)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), constants.TransactionTimeOut)
	defer cancel()

	// Get current user login role and id.
	userID := c.GetInt(constants.ContextAdminID)
	privilegeGroup := c.GetString(constants.ContextAdminPrivilegeGroup)

	// Call service.
	svcOut := handler.UserAdminService.FilterUser(ctx, &userSvc.AdminFilterUserIn{ ... })
	if svcOut.Success == false {
		api.ReturnResponse(c, "filter user", constants.MethodGet, response, svcOut.ErrorMessage, svcOut.ErrorCode, trace.TraceId)
		return
	}

	// Set response.
	response.Users = adminApi.ParseUsers(svcOut.Users)

	// Send response
	api.ReturnResponse(c, "filter user", constants.MethodGet, response, "", http.StatusOK, trace.TraceId)
}
```

- The `module` label string ("filter user") and `constants.MethodXxx` build the
  response message (`"get filter user success"`); keep them the same on the
  error and success calls.
- Bind errors always go through `api.ReturnBindError` (422 with field errors, or
  400). Never send parser error text to the client.
- Validation is declared with `binding:"..."` tags on the `Req` struct. If you
  use a new tag, add a message for it in `api/validation.go`.
- If the request has a secret, sanitize it before it can be logged:
  `sanitized := request; sanitized.Password = ""; trace.Request = sanitized`.
- Paged requests embed `api.PaginateRequest` and use `request.GetLimit()`;
  responses embed `api.PaginationMeta`.
- API DTOs never expose `model` structs directly: map with `ParseX` / `ParseXs`
  in `def_<name>.go`. Format times with `common.ToDateString`.
- JSON field names are `snake_case`.
- Admin endpoints are `POST` for filters (`/filter` with a JSON body) and
  actions; `DELETE` for deletion; `GET` for simple reads.

## Logging

- Services log through `i.Logger` with the trace: `i.Logger.Warn(paramIn.Trace).Msg("Register(): role not found")`,
  `i.Logger.ErrorErr(trace, err).Msg(...)`. Usually `helpers.HandleErr` does
  this for you.
- Code with no request (startup, CLI) uses `logger.InfoNoTrace()` etc.
- Never log passwords, tokens, or hashes.

## Testing

See [workflows/writing-tests.md](workflows/writing-tests.md). In short:
service behavior is tested against a real PostgreSQL (Testcontainers) in
`test/service`, table-driven, with fixtures from `test/fixture`, Moq mocks for
other modules' services, and the small assert helpers in
`test/service/assertions_test.go` (no testify). Data is seeded once per test
and the cases run in order; IDs come from what the seed helpers return; the
`t.Run` body has no case-specific branches; and every case checks every table
the service touches, directly or not. Pure units
(`base/`, `api/`, `server/`) have plain `_test.go` files next to the code.

## Security habits

- Constant-time-ish login: on unknown username call
  `helpers.VerifyDummyPassword` so timing does not reveal whether it exists; use
  the same "invalid username or password" message for both cases.
- Passwords validated with `helpers.ValidatePassword` (8–128 ASCII).
- Mutating admin routes go behind `privilegedGuards` (`RequireActiveAdmin`).
- Don't weaken CORS, trusted proxies, rate limits, or secret validation.
