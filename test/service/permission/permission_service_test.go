package permission_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	permissionRepo "template-go/modules/permission/repository"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/test/fixture"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type privilegeConnector struct {
	rows    [][]driver.Value
	err     error
	queries []privilegeQuery
}

type privilegeQuery struct {
	ctx   context.Context
	query string
	args  []driver.NamedValue
}

func (c *privilegeConnector) Connect(context.Context) (driver.Conn, error) { return c, nil }
func (c *privilegeConnector) Driver() driver.Driver                        { return privilegeDriver{} }
func (c *privilegeConnector) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected Prepare")
}
func (c *privilegeConnector) Close() error              { return nil }
func (c *privilegeConnector) Begin() (driver.Tx, error) { return nil, errors.New("unexpected Begin") }
func (c *privilegeConnector) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.queries = append(c.queries, privilegeQuery{ctx: ctx, query: query, args: args})
	if c.err != nil {
		return nil, c.err
	}
	return &privilegeRows{rows: c.rows}, nil
}

type privilegeDriver struct{}

func (privilegeDriver) Open(string) (driver.Conn, error) { return nil, errors.New("unexpected Open") }

type privilegeRows struct {
	rows [][]driver.Value
}

func (r *privilegeRows) Columns() []string { return []string{"privilege_group_code", "privilege"} }
func (r *privilegeRows) Close() error      { return nil }
func (r *privilegeRows) Next(dest []driver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	copy(dest, r.rows[0])
	r.rows = r.rows[1:]
	return nil
}

func TestPermissionAdminService_HasPrivilege(t *testing.T) {
	type input struct {
		group     string
		privilege string
	}
	type expected struct {
		success   bool
		errorCode int
		allowed   bool
		message   string
		reads     int
	}
	type call struct {
		input    input
		expected expected
	}
	type testCase struct {
		name  string
		err   error
		calls []call
	}

	readErr := errors.New("permission read failed")
	tests := []testCase{
		{
			name: "allow and deny results are cached for all groups and privileges",
			calls: []call{
				{input{"reader", "read"}, expected{success: true, allowed: true, reads: 1}},
				{input{"reader", "read"}, expected{success: true, allowed: true, reads: 1}},
				{input{"reader", "write"}, expected{success: true, reads: 1}},
				{input{"reader", "write"}, expected{success: true, reads: 1}},
				{input{"editor", "write"}, expected{success: true, allowed: true, reads: 1}},
				{input{"unknown", "read"}, expected{success: true, reads: 1}},
			},
		},
		{
			name: "denial on a cache miss and hit",
			calls: []call{
				{input{"reader", "write"}, expected{success: true, reads: 1}},
				{input{"reader", "write"}, expected{success: true, reads: 1}},
			},
		},
		{
			name: "empty group is rejected",
			calls: []call{
				{input{"", "read"}, expected{errorCode: http.StatusBadRequest, message: "PrivilegeGroup Empty"}},
			},
		},
		{
			name: "empty privilege is rejected",
			calls: []call{
				{input{"reader", ""}, expected{errorCode: http.StatusBadRequest, message: "Privilege Empty"}},
			},
		},
		{
			name: "repository failure is returned and not cached",
			err:  readErr,
			calls: []call{
				{input{"reader", "read"}, expected{errorCode: http.StatusInternalServerError, message: readErr.Error(), reads: 1}},
				{input{"reader", "read"}, expected{errorCode: http.StatusInternalServerError, message: readErr.Error(), reads: 2}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connector := &privilegeConnector{
				rows: [][]driver.Value{{"reader", "read"}, {"reader", "list"}, {"editor", "write"}},
				err:  tt.err,
			}
			sqlDB := sql.OpenDB(connector)
			t.Cleanup(func() { _ = sqlDB.Close() })
			db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
			if err != nil {
				t.Fatal(err)
			}
			service := permissionSvc.NewPermissionAdminService(*permissionRepo.NewPermissionStorage(db))
			ctx := context.WithValue(context.Background(), contextKey{}, tt.name)

			for _, step := range tt.calls {
				got := service.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
					Trace:          fixture.TestTrace(),
					PrivilegeGroup: step.input.group,
					Privilege:      step.input.privilege,
				})
				assertEqual(t, "success", step.expected.success, got.Success)
				assertEqual(t, "error code", step.expected.errorCode, got.ErrorCode)
				assertEqual(t, "error message", step.expected.message, got.ErrorMessage)
				assertEqual(t, "is allowed", step.expected.allowed, got.IsAllowed)
				assertEqual(t, "repository reads", step.expected.reads, len(connector.queries))
			}

			for _, query := range connector.queries {
				assertEqual(t, "repository query", `SELECT privilege_group_code, privilege FROM "privilege_group_privileges"`, query.query)
				assertEqual(t, "repository arguments", 0, len(query.args))
				assertEqual[any](t, "repository context", tt.name, query.ctx.Value(contextKey{}))
			}
		})
	}
}

type contextKey struct{}

func assertEqual[T any](t *testing.T, name string, want, got T) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}
