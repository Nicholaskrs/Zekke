package service_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"gorm.io/gorm"

	dto "template-go/base/base"
	"template-go/data/model"
	permissionConst "template-go/modules/permission/permission"
	permissionRepo "template-go/modules/permission/repository"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/test/fixture"
)

type permissionCalls struct {
	rows, queries, creates int
	created                any
}

type permissionTestDB struct {
	db     *gorm.DB
	active bool
	fail   string
	calls  permissionCalls
}

func newPermissionTestDB(t *testing.T) *permissionTestDB {
	t.Helper()
	db, _ := fixture.NewTestDatabase(t)
	f := &permissionTestDB{db: db}
	if err := db.Callback().Row().Before("gorm:row").Register("test:permission_row", func(tx *gorm.DB) {
		if f.active {
			f.calls.rows++
			if f.fail == "row" {
				tx.AddError(errors.New("row failure"))
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Query().Before("gorm:query").Register("test:permission_query", func(tx *gorm.DB) {
		if f.active {
			f.calls.queries++
			if f.fail == "query" || (f.fail == "count" && f.calls.queries == 2) {
				tx.AddError(errors.New("query failure"))
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Create().Before("gorm:create").Register("test:permission_create", func(tx *gorm.DB) {
		if f.active {
			f.calls.creates++
			switch value := tx.Statement.Dest.(type) {
			case **model.UserPrivilegeGroup:
				f.calls.created = **value
			case **model.PrivilegeGroup:
				f.calls.created = **value
			case **model.PrivilegeGroupPrivilege:
				f.calls.created = **value
			default:
				t.Errorf("unexpected create input %T", value)
			}
			if f.fail == "create" {
				tx.AddError(errors.New("create failure"))
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	// A deferred constraint trigger produces a real PostgreSQL commit error after
	// the write has succeeded, so rollback assertions exercise the transaction.
	if err := db.Exec(`CREATE FUNCTION test_fail_permission_commit() RETURNS trigger AS $$
		BEGIN
			IF to_jsonb(NEW)::text LIKE '%commit-failure%' OR
			   (TG_TABLE_NAME = 'user_privilege_groups' AND to_jsonb(NEW)->>'user_id' = '99') THEN
				RAISE EXCEPTION 'commit failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`).Error; err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"user_privilege_groups", "privilege_groups", "privilege_group_privileges"} {
		if err := db.Exec("CREATE CONSTRAINT TRIGGER test_fail_commit AFTER INSERT OR UPDATE ON " + table +
			" DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION test_fail_permission_commit()").Error; err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *permissionTestDB) seed(t *testing.T, privilege string) {
	t.Helper()
	f.active = false
	for _, m := range []any{&model.UserPrivilegeGroup{}, &model.PrivilegeGroupPrivilege{}, &model.PrivilegeGroup{}} {
		if err := f.db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, value := range []any{
		&model.PrivilegeGroup{Code: "admin", Description: "administrator"},
		&model.PrivilegeGroup{Code: "target", Description: "target group"},
		&model.UserPrivilegeGroup{UserID: 42, PrivilegeGroupCode: "old"},
		&model.PrivilegeGroupPrivilege{PrivilegeGroupCode: "admin", Privilege: privilege},
		&model.PrivilegeGroupPrivilege{PrivilegeGroupCode: "target", Privilege: "existing"},
	} {
		if err := f.db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	f.calls = permissionCalls{}
	f.fail = ""
}

func (f *permissionTestDB) service(fail string) permissionSvc.PermissionAdminService {
	f.calls = permissionCalls{}
	f.fail = fail
	f.active = true
	return permissionSvc.NewPermissionAdminService(*permissionRepo.NewPermissionStorage(f.db))
}

type permissionState struct {
	groups     []model.PrivilegeGroup
	users      []model.UserPrivilegeGroup
	privileges []model.PrivilegeGroupPrivilege
}

func (f *permissionTestDB) state(t *testing.T) permissionState {
	t.Helper()
	f.active = false
	var state permissionState
	for _, query := range []struct {
		dest any
		sort string
	}{
		{&state.groups, "id"}, {&state.users, "user_id"}, {&state.privileges, "id"},
	} {
		if err := f.db.Order(query.sort).Find(query.dest).Error; err != nil {
			t.Fatal(err)
		}
	}
	return state
}

func assertPermissionOut(t *testing.T, want dto.BaseOut, got dto.BaseOut) {
	t.Helper()
	assertEqual(t, "success", want.Success, got.Success)
	assertEqual(t, "error code", want.ErrorCode, got.ErrorCode)
	if !want.Success {
		assertNotEmpty(t, "error message", got.ErrorMessage)
	}
}

func permissionInput[T any](value T, change func(*T)) T {
	change(&value)
	return value
}

func TestPermissionAdminService_ChangeAdminPrivilegeRole(t *testing.T) {
	type testCase struct {
		name    string
		input   permissionSvc.ChangeAdminPrivilegeRoleIn
		fail    string
		want    dto.BaseOut
		rows    int
		queries int
		creates int
	}
	valid := permissionSvc.ChangeAdminPrivilegeRoleIn{Trace: fixture.TestTrace(), UserAdminId: 1, AdminPrivilegeGroup: "admin", TargetUserID: 42, NewPrivilegeGroup: "target"}
	tests := []testCase{
		{name: "success", input: valid, want: dto.BaseOut{Success: true}, rows: 1, queries: 1, creates: 1},
		{name: "missing admin id", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.UserAdminId = 0 }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing admin group", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.AdminPrivilegeGroup = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing target user", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.TargetUserID = 0 }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing new group", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.NewPrivilegeGroup = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "unauthorized", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.AdminPrivilegeGroup = "other" }), want: dto.BaseOut{ErrorCode: http.StatusForbidden}, rows: 1},
		{name: "authorization failure", input: valid, fail: "row", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1},
		{name: "unknown group", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.NewPrivilegeGroup = "missing" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}, rows: 1, queries: 1},
		{name: "group lookup failure", input: valid, fail: "query", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, queries: 1},
		{name: "write failure", input: valid, fail: "create", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, queries: 1, creates: 1},
		{name: "commit failure", input: permissionInput(valid, func(in *permissionSvc.ChangeAdminPrivilegeRoleIn) { in.TargetUserID = 99 }), want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, queries: 1, creates: 1},
	}
	f := newPermissionTestDB(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f.seed(t, permissionConst.PVChangeAdminPrivilegeRole)
			before := f.state(t)
			got := f.service(tt.fail).ChangeAdminPrivilegeRole(context.Background(), &tt.input)
			calls := f.calls
			after := f.state(t)
			assertPermissionOut(t, tt.want, got.BaseOut)
			assertEqual(t, "row calls", tt.rows, calls.rows)
			assertEqual(t, "query calls", tt.queries, calls.queries)
			assertEqual(t, "create calls", tt.creates, calls.creates)
			if tt.creates != 0 {
				assertEqual[any](t, "repository input", model.UserPrivilegeGroup{UserID: uint(tt.input.TargetUserID), PrivilegeGroupCode: tt.input.NewPrivilegeGroup}, calls.created)
			}
			if tt.want.Success {
				before.users[0].PrivilegeGroupCode = tt.input.NewPrivilegeGroup
			}
			assertEqual(t, "persisted state", before, after)
		})
	}
}

func TestPermissionAdminService_InsertNewPrivilegeGroup(t *testing.T) {
	type testCase struct {
		name    string
		input   permissionSvc.InsertNewPrivilegeGroupIn
		fail    string
		want    dto.BaseOut
		rows    int
		creates int
	}
	valid := permissionSvc.InsertNewPrivilegeGroupIn{Trace: fixture.TestTrace(), UserAdminId: 1, AdminPrivilegeGroup: "admin", PrivilegeGroup: "new", Description: "new group"}
	tests := []testCase{
		{name: "success", input: valid, want: dto.BaseOut{Success: true}, rows: 1, creates: 1},
		{name: "missing admin id", input: permissionInput(valid, func(in *permissionSvc.InsertNewPrivilegeGroupIn) { in.UserAdminId = 0 }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing admin group", input: permissionInput(valid, func(in *permissionSvc.InsertNewPrivilegeGroupIn) { in.AdminPrivilegeGroup = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing group", input: permissionInput(valid, func(in *permissionSvc.InsertNewPrivilegeGroupIn) { in.PrivilegeGroup = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "unauthorized", input: permissionInput(valid, func(in *permissionSvc.InsertNewPrivilegeGroupIn) { in.AdminPrivilegeGroup = "other" }), want: dto.BaseOut{ErrorCode: http.StatusForbidden}, rows: 1},
		{name: "authorization failure", input: valid, fail: "row", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1},
		{name: "write failure", input: valid, fail: "create", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, creates: 1},
		{name: "commit failure", input: permissionInput(valid, func(in *permissionSvc.InsertNewPrivilegeGroupIn) { in.PrivilegeGroup = "commit-failure" }), want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, creates: 1},
	}
	f := newPermissionTestDB(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f.seed(t, permissionConst.PVInsertPrivilegeGroup)
			before := f.state(t)
			got := f.service(tt.fail).InsertNewPrivilegeGroup(context.Background(), &tt.input)
			calls := f.calls
			after := f.state(t)
			assertPermissionOut(t, tt.want, got.BaseOut)
			assertEqual(t, "row calls", tt.rows, calls.rows)
			assertEqual(t, "query calls", 0, calls.queries)
			assertEqual(t, "create calls", tt.creates, calls.creates)
			if tt.creates != 0 {
				assertEqual[any](t, "repository input", model.PrivilegeGroup{Code: tt.input.PrivilegeGroup, Description: tt.input.Description}, calls.created)
			}
			if tt.want.Success {
				assertEqual(t, "new group count", len(before.groups)+1, len(after.groups))
				assertNotZero(t, "new group ID", after.groups[len(after.groups)-1].ID)
				before.groups = append(before.groups, after.groups[len(after.groups)-1])
				assertEqual(t, "new group code", tt.input.PrivilegeGroup, before.groups[len(before.groups)-1].Code)
				assertEqual(t, "new group description", tt.input.Description, before.groups[len(before.groups)-1].Description)
			}
			assertEqual(t, "persisted state", before, after)
		})
	}
}

func TestPermissionAdminService_AssignPrivilegeToGroup(t *testing.T) {
	type testCase struct {
		name    string
		input   permissionSvc.AssignPrivilegeToGroupIn
		fail    string
		want    dto.BaseOut
		rows    int
		queries int
		creates int
	}
	valid := permissionSvc.AssignPrivilegeToGroupIn{Trace: fixture.TestTrace(), UserAdminId: 1, AdminPrivilegeGroup: "admin", TargetPrivilegeGroup: "target", PrivilegeCode: "new"}
	tests := []testCase{
		{name: "success", input: valid, want: dto.BaseOut{Success: true}, rows: 1, queries: 1, creates: 1},
		{name: "missing admin id", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.UserAdminId = 0 }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing admin group", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.AdminPrivilegeGroup = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing privilege", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.PrivilegeCode = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "missing target group", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.TargetPrivilegeGroup = "" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}},
		{name: "unauthorized", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.AdminPrivilegeGroup = "other" }), want: dto.BaseOut{ErrorCode: http.StatusUnauthorized}, rows: 1},
		{name: "authorization failure", input: valid, fail: "row", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1},
		{name: "unknown group", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.TargetPrivilegeGroup = "missing" }), want: dto.BaseOut{ErrorCode: http.StatusBadRequest}, rows: 1, queries: 1},
		{name: "group lookup failure", input: valid, fail: "query", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, queries: 1},
		{name: "write failure", input: valid, fail: "create", want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, queries: 1, creates: 1},
		{name: "commit failure", input: permissionInput(valid, func(in *permissionSvc.AssignPrivilegeToGroupIn) { in.PrivilegeCode = "commit-failure" }), want: dto.BaseOut{ErrorCode: http.StatusInternalServerError}, rows: 1, queries: 1, creates: 1},
	}
	f := newPermissionTestDB(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f.seed(t, permissionConst.PVAssignPrivilegeToGroup)
			before := f.state(t)
			got := f.service(tt.fail).AssignPrivilegeToGroup(context.Background(), &tt.input)
			calls := f.calls
			after := f.state(t)
			assertPermissionOut(t, tt.want, got.BaseOut)
			assertEqual(t, "row calls", tt.rows, calls.rows)
			assertEqual(t, "query calls", tt.queries, calls.queries)
			assertEqual(t, "create calls", tt.creates, calls.creates)
			if tt.creates != 0 {
				assertEqual[any](t, "repository input", model.PrivilegeGroupPrivilege{PrivilegeGroupCode: tt.input.TargetPrivilegeGroup, Privilege: tt.input.PrivilegeCode}, calls.created)
			}
			if tt.want.Success {
				assertEqual(t, "new privilege count", len(before.privileges)+1, len(after.privileges))
				added := after.privileges[len(after.privileges)-1]
				assertNotZero(t, "new privilege ID", added.ID)
				assertEqual(t, "new privilege group", tt.input.TargetPrivilegeGroup, added.PrivilegeGroupCode)
				assertEqual(t, "new privilege code", tt.input.PrivilegeCode, added.Privilege)
				before.privileges = append(before.privileges, added)
			}
			assertEqual(t, "persisted state", before, after)
		})
	}
}
