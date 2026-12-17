# Architecture

## Request flow

```
HTTP request
  → global middleware (trace → logger → metrics → recovery → CORS)   main.go
  → route group + auth middleware                                    server/router/*.go
  → handler: bind + validate request DTO, build ctx with timeout     modules/<m>/handler.go
  → service: business rules, permission checks, transaction          modules/<m>/svc/
  → repository: GORM queries on the module's own tables              modules/<m>/repository/
  → database
```

Each layer only calls the one below it. Handlers never touch repositories;
repositories never call services.

## Startup and wiring

- `main.go` loads config (`util/config`, reads `config.env`), sets up telemetry,
  the database, Gin middleware, then calls `core.InitClient` and
  `routes.RegisterRoutes`. `go run main.go migrate|seed` runs DB commands
  instead of the server.
- `core/dependencies.go` is the only dependency-injection point. It builds every
  storage (`NewXxxStorage(db)`) and service (`NewXxxService(...)`) and exposes the
  services on `HandlerDependencies`. A new service must be added here.
- `server/router/routes.go` wires three access boundaries, one file each:

| File | Prefix | Auth |
| --- | --- | --- |
| `public.go` | `/api/v1` | `middleware.AuthorizeJWT` (user token) on the authenticated group |
| `admin.go` | `/api/admin` | `middleware.AuthorizeAdminJWT` (admin token); routes that change accounts/permissions also get `RequireActiveAdmin`, which re-checks the admin in the DB |
| `internal.go` | `/api-internal/v1` | `middleware.InternalMiddleware` (`X-API-Key`) |

Each module exposes `SetRouterXxx(group, service, guards...)` functions from its
`router.go`; the `server/router` files decide which group each one attaches to.

## Module anatomy

`modules/user/` is the reference. A full module looks like:

```
modules/<name>/
  router.go                 SetRouterAuthorize / SetRouterAuthenticated / SetRouterInternal / SetRouterAuthenticatedAdmin ...
  handler.go                <Name>Handler for public routes
  admin_handler.go          <Name>AdminHandler for admin routes
  svc/
    <name>_interface.go     <Name>Service interface + every XxxIn / XxxOut struct
    <name>.go               <Name>ServiceImpl + NewXxxService constructor
    <name>_admin_interface.go / <name>_admin.go   admin-side service, same split
  repository/               Go package named after the module (e.g. `package user`)
    storage.go              <Name>Storage + NewXxxRepositoryRead / NewXxxRepositoryWrite
    <name>_read.go          <Name>RepositoryRead (queries)
    <name>_write.go         <Name>RepositoryWrite (embeds Read; Commit, Rollback, mutations)
    dto.go                  filter structs passed into the repository
  permission/constant.go    PVXxx privilege-name constants for admin features
```

Small modules use only what they need (`health` has no repository;
`notification` is service-only).

Package names and import aliases used everywhere:

```go
userSvc "template-go/modules/user/svc"
userRepo "template-go/modules/user/repository"     // package user
permissionSvc "template-go/modules/permission/svc"
apiPublic "template-go/api/public"                 // package api
adminApi "template-go/api/admin"                   // package api
```

## Ownership and cross-module calls

Each module owns its tables (models live in `data/model/`, but ownership is by
module). For example, `users`, `roles`, `refresh_token`, `fcm_tokens` belong to
`user`; `privilege_groups`, `privileges`, `user_privilege_groups`,
`privilege_group_privileges` belong to `permission`.

When one module needs another's data, its service depends on the other's
**service interface**, injected in `core/dependencies.go`:

```go
// modules/user/svc/user_admin.go
type UserAdminServiceImpl struct {
	UserStorage            userRepo.UserStorage
	PermissionAdminService permissionSvc.PermissionAdminService
	...
}
```

## Authentication and authorization

- JWT signing/parsing is in `base/auth`. Access tokens live 15 minutes
  (`constants.AccessTTL`); refresh tokens 30 days (`constants.RefreshTTL`), are
  stored hashed, rotated on every use, and reuse revokes the whole family.
- User and admin tokens have different audiences and are rejected on each
  other's routes.
- Middleware puts the caller into the Gin context: `constants.ContextUserID` for
  users; `constants.ContextAdminID` and `constants.ContextAdminPrivilegeGroup` for
  admins. Handlers read them with `c.GetInt` / `c.GetString`.
- Admin features are gated by **privileges**: a string constant in
  `modules/<m>/permission/constant.go`, seeded in `core/database/seeder.go`, and
  checked in the service through `PermissionAdminService.HasPrivilege`.

## Database

- GORM with MySQL or PostgreSQL (`core/database/`). Code must work on both, so
  avoid driver-specific SQL; prefer GORM builders and `?` placeholders.
- Schema comes from `AutoMigrate` — there are no SQL migration files. New
  models must be added to **both** `mysql_database.go` and `psql_database.go`.
- Soft delete is an explicit `deleted_at` column; queries filter
  `Where("deleted_at IS NULL")` themselves.

## Observability

- Logger: `core/telemetry/logger` (zerolog behind a `Logger` interface). Each
  service creates its own with `logger.NewZerologLogger("<ServiceName>")`.
- Every request has a `*logtrace.LogTrace` (`logtrace.GetLogTrace(c)`), passed
  into services as `Trace` so logs carry the trace ID.
- Tracing (OpenTelemetry) and Prometheus metrics are optional, controlled by config.
