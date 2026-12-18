# Workflow: add a new domain module

Example: a module `article`. Copy the shape of `modules/user/` (or
`modules/permission/` for an admin-only module). Build bottom-up.

## 1. Models — `data/model/article.go`

- Structs with full `gorm` tags and a `TableName()` method; embed
  `Timestamp *Timestamp \`gorm:"embedded"\``; add `DeletedAt` if rows are
  soft-deleted. See [new-model.md](new-model.md).
- Register each model in `MigrateModels` in **both**
  `core/database/mysql_database.go` and `core/database/psql_database.go`.

## 2. Repository — `modules/article/repository/` (`package article`)

- `storage.go`:

  ```go
  type ArticleStorage struct {
  	db *gorm.DB
  }

  // NewArticleStorage creates a new instance of ArticleStorage
  func NewArticleStorage(db *gorm.DB) *ArticleStorage {
  	return &ArticleStorage{db: db}
  }

  // NewArticleRepositoryRead creates a new ArticleRepositoryRead with the provided context.
  // This repository is used only for read operations.
  func (u *ArticleStorage) NewArticleRepositoryRead(ctx context.Context) *ArticleRepositoryRead {
  	return &ArticleRepositoryRead{transaction: u.db.WithContext(ctx)}
  }

  // NewArticleRepositoryWrite creates a new ArticleRepositoryWrite with a new database transaction.
  // The transaction is always started when this method is called.
  func (u *ArticleStorage) NewArticleRepositoryWrite(ctx context.Context) *ArticleRepositoryWrite {
  	tx := u.db.WithContext(ctx).Begin()
  	return &ArticleRepositoryWrite{
  		ArticleRepositoryRead: &ArticleRepositoryRead{transaction: tx},
  		transaction:           tx,
  	}
  }
  ```

- `article_read.go`: `type ArticleRepositoryRead struct { transaction *gorm.DB }` + queries.
- `article_write.go`: `ArticleRepositoryWrite` embedding `*ArticleRepositoryRead`,
  with `Commit(ctx)` / `Rollback(ctx)` copied from `modules/user/repository/user_write.go`
  (span names `ArticleCommitTx` / `ArticleRollbackTx`), plus mutations.
- `dto.go`: filter structs.

## 3. Service — `modules/article/svc/` (`package svc`)

- `article_interface.go`: `ArticleService` interface (doc comment per method) and
  all `In`/`Out` structs.
- `article.go`:

  ```go
  type ArticleServiceImpl struct {
  	ArticleStorage articleRepo.ArticleStorage
  	Logger         logger.Logger
  }

  func NewArticleService(
  	ArticleStorage articleRepo.ArticleStorage,
  ) ArticleService {
  	return &ArticleServiceImpl{
  		ArticleStorage: ArticleStorage,
  		Logger:         logger.NewZerologLogger("ArticleService"),
  	}
  }
  ```

- Depend on other modules only through their **service interfaces** passed into
  the constructor — never their repositories.
- Admin side: `article_admin_interface.go` / `article_admin.go` with
  `ArticleAdminService`, taking `PermissionAdminService` for privilege checks.

## 4. Privileges (admin features) — `modules/article/permission/constant.go`

```go
package permission

const (
	PVFilterArticle = "FilterArticle"
)
```

Add each to the `privileges` list in `core/database/seeder.go`.

## 5. API DTOs

`api/public/api_article.go` + `def_article.go` and/or
`api/admin/api_article.go` + `def_article.go` (all `package api`).

## 6. Handlers and router — `modules/article/`

- `handler.go` / `admin_handler.go`: `ArticleHandler` with `NewArticleHandler(svc)`;
  methods follow the standard handler order (conventions.md).
- `router.go`: `SetRouterAuthenticated(masterGroup, service) *gin.RouterGroup`,
  `SetRouterAuthenticatedAdmin(masterGroup, service, privilegedGuards ...gin.HandlerFunc)`,
  etc. Each creates its handler and a `masterGroup.Group("/article")`.

## 7. Wiring

1. `core/dependencies.go`: add the service field to `HandlerDependencies`, build
   the storage under `// Load Repositories.` and the service under
   `// Load Services.`, and set it in the returned struct.
2. `server/router/public.go` / `admin.go` / `internal.go`: call
   `article.SetRouterXxx(...)` on the right group. Admin mutations get
   `requireActiveAdmin` as a guard.

## 8. Tests

- `test/fixture/article.go` (`ArticleFixture`, `NewArticleFixture(t)`, `SeedX`
  helpers) and `test/fixture/article_query.go` (`ArticleQuery` for assertions).
- If another module mocks your service, add a `//go:generate` line to
  `test/mocks/generate.go` and run `go generate ./test/mocks`.
- `test/service/article_service_test.go`. See [writing-tests.md](writing-tests.md).

## 9. Verify

```sh
gofmt -l . && go build ./... && go vet ./... && go test ./server/... ./test/service
```

Update the README's API overview if the module adds public routes.
