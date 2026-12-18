package service_test

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"template-go/data/model"
	"template-go/modules/permission/permission"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/test/fixture"
	"testing"
)

// callerAdminID is the admin making the call. Admin users live in the user
// module, so the permission tests have no row for it to take an ID from.
const callerAdminID = 10

func TestPermissionAdminService_ChangeAdminPrivilegeRole(t *testing.T) {
	type input struct {
		UserAdminId         int
		AdminPrivilegeGroup string
		TargetUserID        int
		NewPrivilegeGroup   string
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		assigned     *model.UserPrivilegeGroup // the row the call writes
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | ChangeAdminPrivilegeRole     |
	// | Denied            | none                         |
	// | OldGroup          | none                         |
	// | NewGroup          | none                         |
	// +-------------------+------------------------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "OldGroup", Description: "Original"},
		{Code: "NewGroup", Description: "Updated"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVChangeAdminPrivilegeRole,
	})
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | OldGroup        |
	// | 2       | OldGroup        |
	// | 3       | OldGroup        |
	// | 4       | OldGroup        |
	// | 5       | OldGroup        |
	// | 6       | unassigned      |
	// +---------+-----------------+
	seedUserPrivilegeGroups := f.SeedUserPrivilegeGroups(t, []fixture.UserPrivilegeGroupRow{
		{UserID: 1, PrivilegeGroupCode: "OldGroup"},
		{UserID: 2, PrivilegeGroupCode: "OldGroup"},
		{UserID: 3, PrivilegeGroupCode: "OldGroup"},
		{UserID: 4, PrivilegeGroupCode: "OldGroup"},
		{UserID: 5, PrivilegeGroupCode: "OldGroup"},
	})
	// unassignedUserID has no privilege group row.
	const unassignedUserID = 6
	target := func(i int) int { return int(seedUserPrivilegeGroups[i].UserID) }

	tests := []testCase{
		{
			name:  "updates an existing user privilege group",
			input: input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: target(3), NewPrivilegeGroup: "NewGroup"},
			expected: expected{
				success:  true,
				assigned: &model.UserPrivilegeGroup{UserID: seedUserPrivilegeGroups[3].UserID, PrivilegeGroupCode: "NewGroup"},
			},
		},
		{
			name:     "assigning the same group succeeds",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: target(2), NewPrivilegeGroup: "OldGroup"},
			expected: expected{success: true},
		},
		{
			name:  "inserts a privilege group for an unassigned user",
			input: input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: unassignedUserID, NewPrivilegeGroup: "NewGroup"},
			expected: expected{
				success:  true,
				assigned: &model.UserPrivilegeGroup{UserID: unassignedUserID, PrivilegeGroupCode: "NewGroup"},
			},
		},
		{
			name:     "rejects empty UserAdminId",
			input:    input{UserAdminId: 0, AdminPrivilegeGroup: "Admin", TargetUserID: target(0), NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId empty"},
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "", TargetUserID: target(0), NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup empty"},
		},
		{
			name:     "rejects empty TargetUserID",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: 0, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "TargetUserID empty"},
		},
		{
			name:     "rejects empty NewPrivilegeGroup",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: target(0), NewPrivilegeGroup: ""},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "NewPrivilegeGroup empty"},
		},
		{
			name:     "forbids an admin group without the privilege",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Denied", TargetUserID: target(0), NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "forbids an admin group that doesn't exist",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Ghost", TargetUserID: target(0), NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "rejects a new privilege group that doesn't exist",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: target(1), NewPrivilegeGroup: "Ghost"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup doesn't exist"},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", TargetUserID: target(0), NewPrivilegeGroup: "NewGroup"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeUserGroups := f.Query.GetAllUserPrivilegeGroup()
			beforeGroups := f.Query.GetAllPrivilegeGroup()
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()

			// 2. Run it.
			got := f.Service.ChangeAdminPrivilegeRole(ctx, &permissionSvc.ChangeAdminPrivilegeRoleIn{
				Trace:               fixture.TestTrace(),
				UserAdminId:         tt.input.UserAdminId,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				TargetUserID:        tt.input.TargetUserID,
				NewPrivilegeGroup:   tt.input.NewPrivilegeGroup,
			})
			assertEqual(t, "ChangeAdminPrivilegeRole() success", tt.expected.success, got.Success)
			assertEqual(t, "ChangeAdminPrivilegeRole() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "ChangeAdminPrivilegeRole() error message", tt.expected.errorMessage, got.ErrorMessage)

			// 3. Check everything that might have changed.
			wantUserGroups := maps.Clone(beforeUserGroups)
			if tt.expected.assigned != nil {
				wantUserGroups[tt.expected.assigned.UserID] = tt.expected.assigned
			}
			assertEqual(t, "user privilege groups", wantUserGroups, f.Query.GetAllUserPrivilegeGroup())
			assertEqual(t, "privilege groups", beforeGroups, f.Query.GetAllPrivilegeGroup())
			assertEqual(t, "privilege group privileges", beforeGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
		})
	}
}

func TestPermissionAdminService_InsertNewPrivilegeGroup(t *testing.T) {
	type input struct {
		UserAdminId         int
		AdminPrivilegeGroup string
		PrivilegeGroup      string
		Description         string
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		inserted     map[string]string // code -> description of the group the call inserts
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | InsertPrivilegeGroup         |
	// | Denied            | none                          |
	// +-------------------+------------------------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVInsertPrivilegeGroup,
	})

	tests := []testCase{
		{
			name:     "rejects empty UserAdminId",
			input:    input{UserAdminId: 0, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "GroupA", Description: "A group"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId empty"},
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "", PrivilegeGroup: "GroupB", Description: "A group"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup empty"},
		},
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "", Description: "A group"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "NewPrivilegeGroup empty"},
		},
		{
			name:     "forbids an admin group without the permission",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Denied", PrivilegeGroup: "GroupC", Description: "A group"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "inserts a new privilege group",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "NewGroup", Description: "A brand new group"},
			expected: expected{success: true, inserted: map[string]string{"NewGroup": "A brand new group"}},
		},
		{
			name:     "rejects an existing privilege group",
			input:    input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "NewGroup", Description: "Again"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup already exists"},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{UserAdminId: callerAdminID, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "CancelledGroup", Description: "A group"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeGroups := f.Query.GetAllPrivilegeGroup()
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()

			// 2. Run it.
			got := f.Service.InsertNewPrivilegeGroup(ctx, &permissionSvc.InsertNewPrivilegeGroupIn{
				Trace:               fixture.TestTrace(),
				UserAdminId:         tt.input.UserAdminId,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				PrivilegeGroup:      tt.input.PrivilegeGroup,
				Description:         tt.input.Description,
			})
			assertEqual(t, "InsertNewPrivilegeGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "InsertNewPrivilegeGroup() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "InsertNewPrivilegeGroup() error message", tt.expected.errorMessage, got.ErrorMessage)

			// 3. Check everything that might have changed.
			wantGroups := maps.Clone(beforeGroups)
			maps.Copy(wantGroups, tt.expected.inserted)
			assertEqual(t, "privilege groups", wantGroups, f.Query.GetAllPrivilegeGroup())
			assertEqual(t, "privilege group privileges", beforeGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
		})
	}
}

func TestPermissionAdminService_AssignPrivilegeToGroup(t *testing.T) {
	type input struct {
		UserAdminId          int
		AdminPrivilegeGroup  string
		PrivilegeCode        string
		TargetPrivilegeGroup string
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		inserted     []string // "group|privilege" rows the call inserts
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | AssignPrivilegeToGroup       |
	// | Denied            | none                          |
	// | TargetGroup       | none                          |
	// +-------------------+------------------------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "TargetGroup", Description: "Receives new privileges"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVAssignPrivilegeToGroup,
	})
	// Assignable privileges.
	f.SeedPrivileges(t, []string{"ViewReports", "Priv6"})

	tests := []testCase{
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "", UserAdminId: callerAdminID, PrivilegeCode: "Priv1", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup empty"},
		},
		{
			name:     "rejects empty UserAdminId",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: 0, PrivilegeCode: "Priv2", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId empty"},
		},
		{
			name:     "rejects empty PrivilegeCode",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeCode empty"},
		},
		{
			name:     "rejects empty TargetPrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "Priv3", TargetPrivilegeGroup: ""},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "TargetPrivilegeGroup empty"},
		},
		{
			name:     "rejects an admin group without the permission",
			input:    input{AdminPrivilegeGroup: "Denied", UserAdminId: callerAdminID, PrivilegeCode: "Priv4", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "Admin has no permission"},
		},
		{
			name:     "rejects a target group that doesn't exist",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "Priv5", TargetPrivilegeGroup: "Ghost"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup doesn't exist"},
		},
		{
			name:     "rejects a privilege that doesn't exist",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "Ghost", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Privilege doesn't exist"},
		},
		{
			name:     "assigns a privilege to an existing group",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "ViewReports", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{success: true, inserted: []string{"TargetGroup|ViewReports"}},
		},
		{
			name:     "rejects assigning the same privilege twice",
			input:    input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "ViewReports", TargetPrivilegeGroup: "TargetGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Privilege is already assigned to the group"},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{AdminPrivilegeGroup: "Admin", UserAdminId: callerAdminID, PrivilegeCode: "Priv6", TargetPrivilegeGroup: "TargetGroup"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()
			beforeGroups := f.Query.GetAllPrivilegeGroup()
			beforePrivileges := f.Query.GetAllPrivileges()

			// 2. Run it.
			got := f.Service.AssignPrivilegeToGroup(ctx, &permissionSvc.AssignPrivilegeToGroupIn{
				Trace:                fixture.TestTrace(),
				UserAdminId:          tt.input.UserAdminId,
				AdminPrivilegeGroup:  tt.input.AdminPrivilegeGroup,
				PrivilegeCode:        tt.input.PrivilegeCode,
				TargetPrivilegeGroup: tt.input.TargetPrivilegeGroup,
			})
			assertEqual(t, "AssignPrivilegeToGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "AssignPrivilegeToGroup() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "AssignPrivilegeToGroup() error message", tt.expected.errorMessage, got.ErrorMessage)

			// 3. Check everything that might have changed.
			wantGroupPrivileges := append(slices.Clone(beforeGroupPrivileges), tt.expected.inserted...)
			slices.Sort(wantGroupPrivileges)
			assertEqual(t, "privilege group privileges", wantGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
			assertEqual(t, "privilege groups", beforeGroups, f.Query.GetAllPrivilegeGroup())
			assertEqual(t, "privileges", beforePrivileges, f.Query.GetAllPrivileges())
		})
	}
}

func TestPermissionAdminService_HasPrivilege(t *testing.T) {
	type input struct {
		PrivilegeGroup string
		Privilege      string
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		isAllowed    bool
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | ViewReports                   |
	// | Empty             | none                          |
	// +-------------------+------------------------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Empty", Description: "No privileges"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          "ViewReports",
	})

	tests := []testCase{
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{PrivilegeGroup: "", Privilege: "ViewReports"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty Privilege",
			input:    input{PrivilegeGroup: "Admin", Privilege: ""},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Privilege Empty"},
		},
		{
			// Must run before any successful call warms the in-memory cache,
			// otherwise the cache hit path would never touch the context.
			name:      "rejects, Context cancelled",
			input:     input{PrivilegeGroup: "Admin", Privilege: "ViewReports"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "allows a group with the privilege",
			input:    input{PrivilegeGroup: "Admin", Privilege: "ViewReports"},
			expected: expected{success: true, isAllowed: true},
		},
		{
			name:     "disallows a group without the privilege",
			input:    input{PrivilegeGroup: "Empty", Privilege: "ViewReports"},
			expected: expected{success: true, isAllowed: false},
		},
		{
			name:     "disallows an unknown group",
			input:    input{PrivilegeGroup: "Ghost", Privilege: "ViewReports"},
			expected: expected{success: true, isAllowed: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()

			// 2. Run it.

			got := f.Service.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
				Trace:          fixture.TestTrace(),
				PrivilegeGroup: tt.input.PrivilegeGroup,
				Privilege:      tt.input.Privilege,
			})
			assertEqual(t, "HasPrivilege() success", tt.expected.success, got.Success)
			assertEqual(t, "HasPrivilege() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "HasPrivilege() isAllowed", tt.expected.isAllowed, got.IsAllowed)

			// 3. Check everything that might have changed.
			assertEqual(t, "privilege group privileges", beforeGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
		})
	}
}

func TestPermissionAdminService_GetAdminGroupPrivilege(t *testing.T) {
	type input struct {
		UserAdminId int
	}
	type expected struct {
		success             bool
		errorCode           int
		errorMessage        string
		adminPrivilegeGroup string
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	f.SeedPrivilegeGroup(t, fixture.PrivilegeGroupRow{Code: "Admin", Description: "Permission administrator"})
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | unassigned      |
	// +---------+-----------------+
	seedUserPrivilegeGroup := f.SeedUserPrivilegeGroup(t, fixture.UserPrivilegeGroupRow{UserID: 1, PrivilegeGroupCode: "Admin"})
	// unassignedUserID has no privilege group row.
	const unassignedUserID = 2

	tests := []testCase{
		{
			name:     "rejects empty UserAdminId",
			input:    input{UserAdminId: 0},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId Empty"},
		},
		{
			name:     "returns the user's privilege group",
			input:    input{UserAdminId: int(seedUserPrivilegeGroup.UserID)},
			expected: expected{success: true, adminPrivilegeGroup: "Admin"},
		},
		{
			name:     "returns empty for a user without a group",
			input:    input{UserAdminId: unassignedUserID},
			expected: expected{success: true, adminPrivilegeGroup: ""},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{UserAdminId: int(seedUserPrivilegeGroup.UserID)},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeUserGroups := f.Query.GetAllUserPrivilegeGroup()

			// 2. Run it.

			got := f.Service.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: tt.input.UserAdminId,
			})
			assertEqual(t, "GetAdminGroupPrivilege() success", tt.expected.success, got.Success)
			assertEqual(t, "GetAdminGroupPrivilege() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "GetAdminGroupPrivilege() admin privilege group", tt.expected.adminPrivilegeGroup, got.AdminPrivilegeGroup)

			// 3. Check everything that might have changed.
			assertEqual(t, "user privilege groups", beforeUserGroups, f.Query.GetAllUserPrivilegeGroup())
		})
	}
}

func TestPermissionAdminService_CheckAdminGroupPrivilegeExists(t *testing.T) {
	type input struct {
		AdminPrivilegeGroup string
		PrivilegeGroup      string
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		isExists     bool
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | CheckAdminGroupPrivilegeExists|
	// | Denied            | none                          |
	// +-------------------+------------------------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVCheckAdminGroupPrivilegeExists,
	})

	tests := []testCase{
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "", PrivilegeGroup: "Admin"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "Admin", PrivilegeGroup: ""},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup Empty"},
		},
		{
			name:     "forbids an admin group without the permission",
			input:    input{AdminPrivilegeGroup: "Denied", PrivilegeGroup: "Admin"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "checks the target group, not the caller's group",
			input:    input{AdminPrivilegeGroup: "Admin", PrivilegeGroup: "Denied"},
			expected: expected{success: true, isExists: true},
		},
		{
			name:     "reports a missing target group",
			input:    input{AdminPrivilegeGroup: "Admin", PrivilegeGroup: "Missing"},
			expected: expected{success: true, isExists: false},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{AdminPrivilegeGroup: "Admin", PrivilegeGroup: "Denied"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeGroups := f.Query.GetAllPrivilegeGroup()
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()

			// 2. Run it.

			got := f.Service.CheckAdminGroupPrivilegeExists(ctx, &permissionSvc.CheckAdminGroupPrivilegeExistsIn{
				Trace:               fixture.TestTrace(),
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				PrivilegeGroup:      tt.input.PrivilegeGroup,
			})
			assertEqual(t, "CheckAdminGroupPrivilegeExists() success", tt.expected.success, got.Success)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() isExists", tt.expected.isExists, got.IsExists)

			// 3. Check everything that might have changed.
			assertEqual(t, "privilege groups", beforeGroups, f.Query.GetAllPrivilegeGroup())
			assertEqual(t, "privilege group privileges", beforeGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
		})
	}
}

func TestPermissionAdminService_FilterPrivilegeGroup(t *testing.T) {
	type input struct {
		AdminPrivilegeGroup string
		AdminUserId         int
		Page                int
		Limit               int
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		totalRows    int
		listIdx      []int
	}
	type testCase struct {
		name     string
		input    input
		expected expected
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | FilterPrivilegeGroup         |
	// | Denied            | none                          |
	// | Group1..Group5    | none                          |
	// +-------------------+------------------------------+
	seedPrivilegeGroups := f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "Group1", Description: "Group 1"},
		{Code: "Group2", Description: "Group 2"},
		{Code: "Group3", Description: "Group 3"},
		{Code: "Group4", Description: "Group 4"},
		{Code: "Group5", Description: "Group 5"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVFilterPrivilegeGroup,
	})
	totalGroups := int(f.Query.CountPrivilegeGroups())

	tests := []testCase{
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "", AdminUserId: callerAdminID, Page: 1, Limit: 3},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty AdminUserId",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 0, Page: 1, Limit: 3},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminUserId Empty"},
		},
		{
			name:     "rejects non-positive Page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, Page: 0, Limit: 3},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Page Empty"},
		},
		{
			name:     "rejects non-positive Limit",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, Page: 1, Limit: 0},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Limit Empty"},
		},
		{
			name:     "forbids an admin group without the permission",
			input:    input{AdminPrivilegeGroup: "Denied", AdminUserId: callerAdminID, Page: 1, Limit: 3},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "returns the first page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, Page: 1, Limit: 3},
			expected: expected{success: true, listIdx: []int{0, 1, 2}, totalRows: totalGroups},
		},
		{
			name:     "returns the last page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, Page: 3, Limit: 3},
			expected: expected{success: true, listIdx: []int{6}, totalRows: totalGroups},
		},
		{
			name:     "returns an empty page beyond the end",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, Page: 10, Limit: 3},
			expected: expected{success: true, listIdx: []int{}, totalRows: totalGroups},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			// 1. Previous data.
			beforeGroups := f.Query.GetAllPrivilegeGroup()
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()

			// 2. Run it.

			got := f.Service.FilterPrivilegeGroup(ctx, &permissionSvc.FilterPrivilegeGroupIn{
				Trace:               fixture.TestTrace(),
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				AdminUserId:         tt.input.AdminUserId,
				Page:                tt.input.Page,
				Limit:               tt.input.Limit,
			})
			assertEqual(t, "FilterPrivilegeGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "FilterPrivilegeGroup() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "FilterPrivilegeGroup() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "FilterPrivilegeGroup() list count", len(tt.expected.listIdx), len(got.List))
			assertEqual(t, "FilterPrivilegeGroup() total rows", tt.expected.totalRows, got.TotalRows)

			for idx, data := range got.List {
				assertEqual(t, "FilterPrivilegeGroup() list data", seedPrivilegeGroups[tt.expected.listIdx[idx]], data)
			}

			// 3. Check everything that might have changed.
			assertEqual(t, "privilege groups", beforeGroups, f.Query.GetAllPrivilegeGroup())
			assertEqual(t, "privilege group privileges", beforeGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
		})
	}
}

func TestPermissionAdminService_FilterPrivilegeGroupPrivileges(t *testing.T) {
	type input struct {
		AdminPrivilegeGroup string
		AdminUserId         int
		PrivilegeGroup      string
		Page                int
		Limit               int
	}
	type expected struct {
		success      bool
		errorCode    int
		errorMessage string
		listIdx      []int
		totalRows    int
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +-------------------+------------------------------+
	// | Privilege group   | Privileges                   |
	// +-------------------+------------------------------+
	// | Admin             | FilterPrivilege              |
	// | Denied            | none                          |
	// | TargetGroup       | Priv1, Priv2, Priv3           |
	// | OtherGroup        | PrivX, PrivY                  |
	// +-------------------+------------------------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "TargetGroup", Description: "Has privileges"},
		{Code: "OtherGroup", Description: "Has other privileges"},
	})
	seedPrivilegeGroupPrivileges := f.SeedPrivilegeGroupPrivileges(t, []fixture.PrivilegeGroupPrivilegeRow{
		{PrivilegeGroupCode: "Admin", Privilege: permission.PVFilterPrivilege},
		{PrivilegeGroupCode: "TargetGroup", Privilege: "Priv1"},
		{PrivilegeGroupCode: "TargetGroup", Privilege: "Priv2"},
		{PrivilegeGroupCode: "TargetGroup", Privilege: "Priv3"},
		{PrivilegeGroupCode: "OtherGroup", Privilege: "PrivX"},
		{PrivilegeGroupCode: "OtherGroup", Privilege: "PrivY"},
	})

	tests := []testCase{
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "", AdminUserId: callerAdminID, PrivilegeGroup: "TargetGroup", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty AdminUserId",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 0, PrivilegeGroup: "TargetGroup", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminUserId Empty"},
		},
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, PrivilegeGroup: "", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup Empty"},
		},
		{
			name:     "rejects non-positive Page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, PrivilegeGroup: "TargetGroup", Page: 0, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Page Empty"},
		},
		{
			name:     "rejects non-positive Limit",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, PrivilegeGroup: "TargetGroup", Page: 1, Limit: 0},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Limit Empty"},
		},
		{
			name:     "forbids an admin group without the permission",
			input:    input{AdminPrivilegeGroup: "Denied", AdminUserId: callerAdminID, PrivilegeGroup: "TargetGroup", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "returns privileges scoped to the requested group",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, PrivilegeGroup: "TargetGroup", Page: 1, Limit: 10},
			expected: expected{success: true, listIdx: []int{1, 2, 3}, totalRows: 3},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{AdminPrivilegeGroup: "Admin", AdminUserId: callerAdminID, PrivilegeGroup: "TargetGroup", Page: 1, Limit: 10},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx == true {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			// 1. Previous data.
			beforeGroupPrivileges := f.Query.GetAllPrivilegeGroupPrivilege()

			// 2. Run it.

			got := f.Service.FilterPrivilegeGroupPrivileges(ctx, &permissionSvc.FilterPrivilegeGroupPrivilegesIn{
				Trace:               fixture.TestTrace(),
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				AdminUserId:         tt.input.AdminUserId,
				PrivilegeGroup:      tt.input.PrivilegeGroup,
				Page:                tt.input.Page,
				Limit:               tt.input.Limit,
			})
			assertEqual(t, "FilterPrivilegeGroupPrivileges() success", tt.expected.success, got.Success)
			assertEqual(t, "FilterPrivilegeGroupPrivileges() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "FilterPrivilegeGroupPrivileges() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "FilterPrivilegeGroupPrivileges() list count", len(tt.expected.listIdx), len(got.List))
			assertEqual(t, "FilterPrivilegeGroupPrivileges() total rows", tt.expected.totalRows, got.TotalRows)

			for key, idx := range tt.expected.listIdx {
				assertEqual(t, "FilterPrivilegeGroupPrivileges() list data", seedPrivilegeGroupPrivileges[idx], got.List[key])
			}

			// 3. Check everything that might have changed.
			assertEqual(t, "privilege group privileges", beforeGroupPrivileges, f.Query.GetAllPrivilegeGroupPrivilege())
		})
	}
}

// A privilege granted through AssignPrivilegeToGroup must be visible to the very next
// HasPrivilege call, even when the cache was already warm.
func TestPermissionAdminService_AssignPrivilegeToGroup_InvalidatesCache(t *testing.T) {
	f := fixture.NewPermissionFixture(t)
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "TargetGroup", Description: "Gets a new privilege"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVAssignPrivilegeToGroup,
	})
	f.SeedPrivilege(t, permission.PVFilterPrivilege)
	ctx := context.Background()

	check := func() bool {
		t.Helper()
		out := f.Service.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
			Trace:          fixture.TestTrace(),
			PrivilegeGroup: "TargetGroup",
			Privilege:      permission.PVFilterPrivilege,
		})
		assertTrue(t, "HasPrivilege() success", out.Success)
		return out.IsAllowed
	}

	// Warm the cache with the "not allowed" answer.
	assertEqual(t, "allowed before assignment", false, check())

	out := f.Service.AssignPrivilegeToGroup(ctx, &permissionSvc.AssignPrivilegeToGroupIn{
		Trace:                fixture.TestTrace(),
		UserAdminId:          callerAdminID,
		AdminPrivilegeGroup:  "Admin",
		TargetPrivilegeGroup: "TargetGroup",
		PrivilegeCode:        permission.PVFilterPrivilege,
	})
	assertTrue(t, "AssignPrivilegeToGroup() success", out.Success)

	assertEqual(t, "allowed right after assignment", true, check())
}
