# Zekke

Zekke is a Go HTTP service starter with user and administrator APIs, JWT and API-key authentication, database-backed services, and optional telemetry. Its current application is built around Gin, GORM, and MySQL or PostgreSQL.

## What is implemented

- Health-check, user authentication and profile, refresh-token, and FCM-token endpoints.
- Administrator user and privilege-group operations.
- JWT middleware for authenticated API groups (separate user and admin token audiences) and `X-API-Key` middleware for internal routes.
- Per-IP rate limiting on login and refresh, panic recovery, and graceful shutdown on `SIGINT`/`SIGTERM`.
- GORM models, explicit schema migration and seed commands, and MySQL/PostgreSQL drivers.
- Structured request logging, optional OpenTelemetry tracing, and optional Prometheus metrics.
- An AWS S3 storage implementation wired into the dependency container.

Redis client code and Firebase notification services (Firebase Admin SDK v4) are present, but neither is wired into the application startup. The FCM-token endpoints store tokens; they do not enable Firebase message delivery by themselves.

## Technology and architecture

| Component | Role |
| --- | --- |
| Go 1.26 | Application runtime |
| Gin | HTTP server, middleware, and routing |
| GORM | Database access and `AutoMigrate` schema updates |
| MySQL / PostgreSQL | Supported application database drivers |
| Viper | Reads `config.env` into the application configuration |
| Zerolog | Structured application and HTTP request logs |
| OpenTelemetry / Prometheus | Optional tracing export and Prometheus metrics |
| AWS SDK for Go v2 | S3-compatible object uploads |

`main.go` loads configuration, initializes telemetry and the database, builds the Gin middleware chain, wires repositories and services, registers routes, and starts the HTTP server. The `migrate` and `seed` CLI commands perform database operations without starting the server.

```mermaid
flowchart LR
    Config[config.env] --> Main[main.go]
    Main --> Router[Gin router and middleware]
    Main --> DI[Dependency wiring]
    Router --> Handlers[HTTP handlers]
    Handlers --> Services[Domain services]
    Services --> Repos[Repositories]
    Repos --> GORM[GORM]
    GORM --> DB[(MySQL or PostgreSQL)]
    Router --> Telemetry[Logging, tracing, metrics]
    DI --> S3[AWS S3 storage]
```

## Project layout

```text
.
├── api/                  Request/response DTOs and API helpers
│   ├── admin/
│   └── public/
├── base/                 Shared DTOs, constants, helpers, and JWT signing/parsing (base/auth)
├── core/
│   ├── database/          MySQL/PostgreSQL engines, migration, and seeding
│   ├── cache/             Redis client constructor (not wired at startup)
│   └── telemetry/         Logger, tracing, and metrics
├── data/model/            GORM models
├── modules/               Health, user, permission, and notification domains
│   └── */                 HTTP handlers/router, services, and repositories where applicable
├── server/
│   ├── middleware/        JWT, internal API-key, rate-limit, and recovery middleware
│   └── router/            Route-group registration
├── test/
│   ├── database/          MySQL migration/seed test
│   ├── mocks/             Generated Moq service doubles
│   └── service/           Service tests
├── util/                  Configuration, Firebase, log-trace, and storage helpers
├── config.env.example     Sample local configuration
└── main.go                Application entry point and database CLI
```

## Prerequisites

- Go 1.26 or newer (the module declares `go 1.26.0`).
- MySQL or PostgreSQL for running the application.
- Docker for the service test suite, which starts PostgreSQL with Testcontainers.
- An OTLP gRPC collector only if tracing is enabled; AWS credentials and an S3-compatible bucket only when using uploads.

The repository does not include a Docker Compose file, database provisioning scripts, or SQL migration files. Provision the database service and an empty database separately before starting the application.

## Local setup

Clone the repository and work from its root:

```sh
git clone https://github.com/Nicholaskrs/Zekke.git
cd Zekke
```

Copy the sample configuration:

```sh
cp config.env.example config.env
```

Edit `config.env` for your local database, set `DB_DRIVER` to `mysql` or `postgres`, and generate new authentication secrets:

```sh
openssl rand -base64 48   # JWT_SECRET (at least 32 characters)
openssl rand -hex 24      # API_KEY (at least 16 characters)
```

The server refuses to start when `JWT_SECRET` or `API_KEY` is empty or shorter than the minimum. Any value of that length is accepted, so use a random one outside local development. Make sure the configured database already exists. The committed example uses MySQL settings; PostgreSQL uses its own host port and driver setting.

Start the application:

```sh
go run main.go
```

The server listens on the address in `SERVER_PORT` (the example uses `:9000`). Check that the server is running by requesting `GET /api/v1/health`.

To initialize a database explicitly, run these from the repository root:

```sh
go run main.go migrate
go run main.go seed
```

The commands can also be run together as `go run main.go migrate seed`. Migrations use GORM `AutoMigrate`; there are no versioned SQL migration files. Seeding runs in a transaction and creates initial roles, privileges, and a built-in `superuser` administrator. Set `SEED_ADMIN_PASSWORD` in `config.env` or the environment before seeding. If unset or empty, it defaults to `toor` and logs a warning: **this default is insecure and must not be used in production**. Use a strong, unique ASCII secret for production: new and changed passwords must be 8–128 ASCII characters. The environment variable takes precedence over `config.env`, including when empty.

If a migration or seed command fails, execution stops and the process exits with a nonzero status.

Seeding does not change an existing `superuser` password. If the account already uses the default, change its password through the admin API; setting `SEED_ADMIN_PASSWORD` and reseeding will not replace it.

## Configuration

`config.env` is required: `util/config` reads that file from the working directory. The values in `config.env.example` are sample settings, not application-level defaults. Use private values for secrets; do not commit your edited `config.env`.

For example, the relevant local settings might look like this; adjust database credentials to match the database you provisioned, and replace both authentication placeholders:

```env
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_NAME=zekke
DB_USER=zekke
DB_PASSWORD=replace-with-your-local-database-password
DB_SSLMODE=disable
JWT_SECRET=<output of openssl rand -base64 48>
JWT_ISSUER=zekke-local
API_KEY=<output of openssl rand -hex 24>
SERVER_PORT=:9000
LOG_LEVEL=debug
HOST_DOMAIN=http://localhost:3000
OTEL_TRACE_ENDPOINT=
OTEL_METRICS_ENABLED=false
```

| Variable(s) | Purpose and notes |
| --- | --- |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_HOST`, `DB_PORT` | Database connection. `DB_NAME` must refer to a database that already exists. |
| `DB_DRIVER` | Selects `mysql` or `postgres`. |
| `DB_SSLMODE` | PostgreSQL `sslmode`. Defaults to `require`; set `disable` for a local database without TLS. |
| `DB_TIMEZONE` | Database session timezone. The application stores timestamps in UTC. |
| `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS` | SQL connection-pool limits. |
| `JWT_SECRET`, `JWT_ISSUER` | HS256 signing secret (at least 32 characters) and the issuer that tokens must carry. |
| `API_KEY` | Expected value of the `X-API-Key` header on internal routes and the metrics endpoint (at least 16 characters). |
| `SEED_ADMIN_PASSWORD` | Initial `superuser` password when seeding; unset or empty uses the insecure `toor` development default. Does not update an existing account. |
| `SERVER_PORT` | Gin server listen address, for example `:9000`. |
| `LOG_LEVEL` | Application log level (`debug`, `info`, `warn`, `error`); defaults to `info`. |
| `LOG_TYPE` | Set to `1` to enable GORM SQL query logging. It logs query values, including password and token hashes, so keep it off outside local debugging. |
| `OTEL_TRACE_ENDPOINT` | OTLP gRPC collector endpoint. An empty value disables trace export. |
| `OTEL_METRICS_ENABLED` | Boolean toggle for runtime and HTTP metrics plus the Prometheus endpoint. |
| `STORAGE_REGION`, `STORAGE_BUCKET`, `STORAGE_BASE_PATH`, `STORAGE_BASE_URL` | AWS S3 region, bucket, object-key prefix, and URL prefix for uploads. AWS credentials use the SDK's default credential chain. |
| `REDIS_ADDR`, `REDIS_PORT`, `REDIS_USERNAME`, `REDIS_PASSWORD` | Parsed Redis settings; Redis is not currently initialized by the application. |
| `HOST_DOMAIN` | Comma-separated browser origins allowed by CORS, for example `https://app.example.com`. Empty allows no cross-origin browser requests. Credentials (cookies) are never allowed. |
| `TRUSTED_PROXIES` | Comma-separated reverse-proxy IPs or CIDRs whose `X-Forwarded-For` is trusted for the client IP used by rate limiting. Empty trusts none. |

For local development, the example file contains sample database, server, and telemetry values. Replace its authentication values and adjust the database driver/port to match your local service. Disable metrics with `OTEL_METRICS_ENABLED=false` and traces with an empty `OTEL_TRACE_ENDPOINT` if you do not have telemetry infrastructure.

## API overview

Routes are registered by access boundary in `server/router/public.go`, `admin.go`, and `internal.go`, with domain routes under `modules/`. `server/router/routes.go` wires the groups together.

| Route group | Examples | Access |
| --- | --- | --- |
| `/api/v1` | `GET /health`, `POST /auth/login`, `POST /user/refresh`, `GET /user/profile` | Health, login and refresh need no access token; other user routes need a user access token. |
| `/api/admin` | `POST /auth/login`, `POST /user/refresh`, `POST /user/filter`, `DELETE /user/user`, `POST /privilege-group/filter` | Login and refresh need no access token; other routes need an admin access token. Routes that change accounts or permissions also re-check the admin in the database. |
| `/api-internal/v1` | `POST /user/register` | Requires the configured `X-API-Key`. |
| `/prometheus` | `GET /metrics` | Registered only when metrics are enabled; requires `X-API-Key`. |

Access tokens are sent as `Authorization: Bearer <token>` (cookies are not read) and expire after 15 minutes. User tokens are rejected on admin routes and vice versa. To renew, `POST` the refresh token as `{"refresh_token": "..."}` to the group's `/user/refresh`; the response holds a new `access_token` and a new `refresh_token`, and the old refresh token stops working. Reusing a refresh token that was already rotated revokes every token in its family. Admin read routes trust the token for its lifetime. Routes that change accounts or permissions (`DELETE /user/user`, `POST /user/register`, `/privilege-group/create`, `/privilege-group/assign`, `/privilege/assign`) first check in the database that the admin still exists and use their current privilege group. A deleted or regrouped admin therefore loses those routes immediately, but can keep using read routes until the access token expires (at most 15 minutes).

Login and refresh are rate limited per client IP (a burst of 10, then one request every 6 seconds); over the limit they answer `429`. Error responses use the body `{"trace_id": "...", "message": "..."}`.

The `/api/v1` examples above are paths relative to the application root. The full health-check URL with the sample server port is `http://localhost:9000/api/v1/health`.

All groups share the same listener. The internal prefix and API key do not make routes network-private; restrict internal and metrics endpoints using network or proxy policy before deployment.

## Testing

Run the tests that need no database (route access boundaries, middleware, JWT, config, helpers):

```sh
go test ./server/... ./base/... ./util/config ./api
```

The service tests in `test/service` exercise service behavior using PostgreSQL. Their `TestMain` starts one PostgreSQL 16 Testcontainer for the package run; each test creates and migrates an isolated database. Docker must be running, and the PostgreSQL image must be available to the Docker daemon. These are database-backed integration/service tests, not a pure unit-only suite.

Run the service tests:

```sh
go test ./test/service
```

Run them with the race detector:

```sh
go test -race ./test/service
```

`test/database` migrates, seeds and logs in against a MySQL 8.4 Testcontainer. It takes longer and is skipped with `-short`:

```sh
go test ./test/database
```

`DB_TIMEZONE` may be set for the test database; tests use `UTC` when it is unset. When changing an interface with generated doubles, regenerate the mocks with:

```sh
go generate ./test/mocks
```

## Observability and development notes

- Zerolog emits structured logs, and Gin requests are logged with status, path, latency, and trace/request context.
- Tracing exports over OTLP gRPC when `OTEL_TRACE_ENDPOINT` is non-empty.
- When `OTEL_METRICS_ENABLED=true`, HTTP/runtime metrics are exposed at `/prometheus/metrics`, protected by `X-API-Key`.
- CORS allows only the origins in `HOST_DOMAIN` and never allows credentials.
- MySQL and PostgreSQL migrate the same models, including the permission tables.
- `migrate` adds unique indexes (refresh-token hash, privilege codes, privilege-group assignments, and per-user FCM tokens). On an existing database, remove duplicate rows in those tables before migrating.
- On `SIGINT`/`SIGTERM` the server stops accepting connections, waits up to 15 seconds for in-flight requests, flushes traces, and closes the database pool.
- Notification/Firebase and Redis components exist in the source tree but require further application wiring before they are part of the running service.
