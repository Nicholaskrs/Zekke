# Workflow: add a model (table) and its repository methods

## 1. Decide the owner

Every table belongs to exactly one module. Only that module's repository may
query it. If two modules need it, the non-owner goes through the owner's
service.

## 2. Define the model in `data/model/`

Follow `data/model/users.go`:

```go
type Article struct {
	ID         uint       `gorm:"primaryKey;column:id"`
	ExternalID string     `gorm:"column:external_id;type:char(36);uniqueIndex"` // uuid, safe to expose
	AuthorID   uint       `gorm:"column:author_id;type:int;index"`
	Title      string     `gorm:"column:title;type:varchar(255)"`
	DeletedAt  *time.Time `gorm:"column:deleted_at"`
	Timestamp  *Timestamp `gorm:"embedded"`
}

func (Article) TableName() string {
	return "articles"
}
```

- Always give `column:` and `type:`; use types valid on MySQL **and** PostgreSQL
  (`varchar(n)`, `char(36)`, `int`, `text`, `boolean`).
- Add `index` / `uniqueIndex` where queries filter or uniqueness is required.
  The README notes that adding a unique index to an existing table requires
  removing duplicates first. Say so in your change description.
- Optional time fields are `*time.Time`.

## 3. Register for migration

Add `&model.Article{}` to `MigrateModels` in both
`core/database/mysql_database.go` and `core/database/psql_database.go`. The
test fixture database migrates through these too, so a forgotten entry shows up
as "relation does not exist" in tests.

## 4. Seed data (if needed)

Reference data (roles, privileges) is seeded idempotently in
`core/database/seeder.go` with `FirstOrCreate`, inside the single seeding
transaction.

## 5. Repository methods

Add them to the owning module's `<m>_read.go` / `<m>_write.go`, using the verb
and query conventions in [conventions.md](../conventions.md#repositories-and-database):

```go
// FindArticleByExternalID retrieves an article by its external id.
func (r *ArticleRepositoryRead) FindArticleByExternalID(externalID string) (*model.Article, error) {
	var article model.Article
	if err := r.transaction.
		Where("external_id = ?", externalID).
		Where("deleted_at IS NULL").
		First(&article).Error; err != nil {
		return nil, helpers.Wrap(err)
	}
	return &article, nil
}
```

Soft delete is an `UPDATE deleted_at`, and returns `gorm.ErrRecordNotFound`
when nothing matched (see `DeleteUserByID`).

## 6. Test helpers

Add a `SeedX` helper to the module's fixture and query helpers (`FindAll`,
`CountX`) to its `*_query.go` so tests can assert on stored rows.
