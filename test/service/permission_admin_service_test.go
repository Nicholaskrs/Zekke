package service_test

import (
	"context"
	"net/http"
	"strings"
	"template-go/modules/permission/permission"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/test/fixture"
	"testing"
)

const permissionAdminGroup = "Admin"

func seedPermissionAdmin(t *testing.T, f *fixture.PermissionFixture, privileges ...string) {
	t.Helper()
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: permissionAdminGroup, Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
	})
	rows := make([]fixture.PrivilegeGroupPrivilegeRow, 0, len(privileges))
	for _, privilege := range privileges {
		rows = append(rows, fixture.PrivilegeGroupPrivilegeRow{
			PrivilegeGroupCode: permissionAdminGroup,
			Privilege:          privilege,
		})
	}
	f.SeedPrivilegeGroupPrivileges(t, rows)
}

func cancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestPermissionAdminService_ChangeAdminPrivilegeRole(t *testing.T) {
	type input struct {
		UserAdminId         int
		AdminPrivilegeGroup string
		TargetUserID        int
		NewPrivilegeGroup   string
	}
	type expected struct {
		success        bool
		errorCode      int
		persistedGroup string
		countDelta     int64
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, permission.PVChangeAdminPrivilegeRole)
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "OldGroup", Description: "Original"},
		{Code: "NewGroup", Description: "Updated"},
	})
	for _, userID := range []uint{1, 2, 3, 4, 5} {
		f.SeedUserPrivilegeGroup(t, userID, "OldGroup")
	}

	// Load the permission cache before the dependency-failure case.
	assertTrue(t, "admin can change privilege roles", f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
		PrivilegeGroup: permissionAdminGroup,
		Privilege:      permission.PVChangeAdminPrivilegeRole,
	}).IsAllowed)

	tests := []testCase{
		{
			name:        "returns an error when the repository query is canceled",
			input:       input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected:    expected{errorCode: http.StatusInternalServerError, persistedGroup: "OldGroup"},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty admin id",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, persistedGroup: "OldGroup"},
		},
		{
			name:     "rejects an empty admin privilege group",
			input:    input{UserAdminId: 10, TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, persistedGroup: "OldGroup"},
		},
		{
			name:     "rejects an empty target user id",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty new privilege group",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: 1},
			expected: expected{errorCode: http.StatusBadRequest, persistedGroup: "OldGroup"},
		},
		{
			name:     "rejects a caller without the required privilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Denied", TargetUserID: 2, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusForbidden, persistedGroup: "OldGroup"},
		},
		{
			name:     "rejects a privilege group that does not exist",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: 3, NewPrivilegeGroup: "Missing"},
			expected: expected{errorCode: http.StatusBadRequest, persistedGroup: "OldGroup"},
		},
		{
			name:     "database rejects an overflowing target id without changing assignments",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: -1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusInternalServerError},
		},
		{
			name:     "updates an existing user privilege group",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: 4, NewPrivilegeGroup: "NewGroup"},
			expected: expected{success: true, persistedGroup: "NewGroup"},
		},
		{
			name:     "assigns a privilege group to a user without an existing assignment",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetUserID: 6, NewPrivilegeGroup: "NewGroup"},
			expected: expected{success: true, persistedGroup: "NewGroup", countDelta: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			initialCount := f.Query.CountUserPrivilegeGroups()
			got := f.Service.ChangeAdminPrivilegeRole(ctx, &permissionSvc.ChangeAdminPrivilegeRoleIn{
				Trace:               fixture.TestTrace(),
				UserAdminId:         tt.input.UserAdminId,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				TargetUserID:        tt.input.TargetUserID,
				NewPrivilegeGroup:   tt.input.NewPrivilegeGroup,
			})
			assertEqual(t, "ChangeAdminPrivilegeRole() success", tt.expected.success, got.Success)
			assertEqual(t, "ChangeAdminPrivilegeRole() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "UserPrivilegeGroupCount", initialCount+tt.expected.countDelta, f.Query.CountUserPrivilegeGroups())
			if tt.input.TargetUserID > 0 && tt.expected.persistedGroup != "" {
				assertEqual(t, "Persisted privilege group", tt.expected.persistedGroup, f.Query.FindUserPrivilegeGroup(uint(tt.input.TargetUserID)).PrivilegeGroupCode)
			}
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
		success   bool
		errorCode int
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, permission.PVInsertPrivilegeGroup)
	assertTrue(t, "admin can insert privilege groups", f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
		PrivilegeGroup: permissionAdminGroup,
		Privilege:      permission.PVInsertPrivilegeGroup,
	}).IsAllowed)
	tests := []testCase{
		{
			name:        "returns an error when the repository query is canceled",
			input:       input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, PrivilegeGroup: "Canceled", Description: "Canceled"},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty admin id",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, PrivilegeGroup: "NoAdmin", Description: "No admin"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty admin privilege group",
			input:    input{UserAdminId: 10, PrivilegeGroup: "NoGroup", Description: "No admin group"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty privilege group code",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, Description: "No code"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a caller without the required privilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Denied", PrivilegeGroup: "DeniedInsert"},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "inserts a new privilege group",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, PrivilegeGroup: "NewGroup", Description: "Read-only access"},
			expected: expected{success: true},
		},
		{
			name:     "database rejects a description longer than its column",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, PrivilegeGroup: "TooLong", Description: strings.Repeat("x", 256)},
			expected: expected{errorCode: http.StatusInternalServerError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			countBefore := f.Query.CountPrivilegeGroups()
			got := f.Service.InsertNewPrivilegeGroup(ctx, &permissionSvc.InsertNewPrivilegeGroupIn{
				Trace:               fixture.TestTrace(),
				UserAdminId:         tt.input.UserAdminId,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				PrivilegeGroup:      tt.input.PrivilegeGroup,
				Description:         tt.input.Description,
			})
			assertEqual(t, "InsertNewPrivilegeGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "InsertNewPrivilegeGroup() error code", tt.expected.errorCode, got.ErrorCode)
			if tt.expected.success {
				group := f.Query.FindPrivilegeGroupByCode(tt.input.PrivilegeGroup)
				assertEqual(t, "PrivilegeGroup.Code", tt.input.PrivilegeGroup, group.Code)
				assertEqual(t, "PrivilegeGroup.Description", tt.input.Description, group.Description)
				assertEqual(t, "PrivilegeGroupCount", countBefore+1, f.Query.CountPrivilegeGroups())
			} else {
				assertEqual(t, "PrivilegeGroupCount", countBefore, f.Query.CountPrivilegeGroups())
				if tt.input.PrivilegeGroup != "" {
					assertEqual(t, "Failed privilege group count", int64(0), f.Query.CountPrivilegeGroupsByCode(tt.input.PrivilegeGroup))
				}
			}
		})
	}
}

func TestPermissionAdminService_AssignPrivilegeToGroup(t *testing.T) {
	type input struct {
		UserAdminId          int
		AdminPrivilegeGroup  string
		TargetPrivilegeGroup string
		PrivilegeCode        string
	}
	type expected struct {
		success   bool
		errorCode int
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, permission.PVAssignPrivilegeToGroup)
	f.SeedPrivilegeGroup(t, fixture.PrivilegeGroupRow{Code: "Target", Description: "Target group"})
	assertTrue(t, "admin can assign privileges", f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
		PrivilegeGroup: permissionAdminGroup,
		Privilege:      permission.PVAssignPrivilegeToGroup,
	}).IsAllowed)

	tests := []testCase{
		{
			name:        "returns an error when the repository query is canceled",
			input:       input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetPrivilegeGroup: "Target", PrivilegeCode: "Canceled"},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty admin privilege group",
			input:    input{UserAdminId: 10, TargetPrivilegeGroup: "Target", PrivilegeCode: "Read"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty admin id",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, TargetPrivilegeGroup: "Target", PrivilegeCode: "Read"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty privilege code",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetPrivilegeGroup: "Target"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty target group",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, PrivilegeCode: "Read"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a caller without the required privilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Denied", TargetPrivilegeGroup: "Target", PrivilegeCode: "Denied"},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
		{
			name:     "rejects a target group that does not exist",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetPrivilegeGroup: "Missing", PrivilegeCode: "Missing"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "database rejects a privilege code longer than its column without partial assignment",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetPrivilegeGroup: "Target", PrivilegeCode: strings.Repeat("x", 256)},
			expected: expected{errorCode: http.StatusInternalServerError},
		},
		{
			name:     "assigns a privilege and persists the association",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: permissionAdminGroup, TargetPrivilegeGroup: "Target", PrivilegeCode: "Read"},
			expected: expected{success: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			initialCount := f.Query.CountPrivilegeGroupPrivileges()
			got := f.Service.AssignPrivilegeToGroup(ctx, &permissionSvc.AssignPrivilegeToGroupIn{
				Trace:                fixture.TestTrace(),
				UserAdminId:          tt.input.UserAdminId,
				AdminPrivilegeGroup:  tt.input.AdminPrivilegeGroup,
				TargetPrivilegeGroup: tt.input.TargetPrivilegeGroup,
				PrivilegeCode:        tt.input.PrivilegeCode,
			})
			assertEqual(t, "AssignPrivilegeToGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "AssignPrivilegeToGroup() error code", tt.expected.errorCode, got.ErrorCode)
			if tt.expected.success {
				privileges := f.Query.FindPrivilegeGroupPrivileges(tt.input.TargetPrivilegeGroup)
				if len(privileges) != 1 {
					t.Fatalf("PrivilegeGroupPrivileges = %d, want 1", len(privileges))
				}
				assertEqual(t, "PrivilegeGroupPrivilege.Privilege", tt.input.PrivilegeCode, privileges[0].Privilege)
				assertEqual(t, "PrivilegeGroupPrivilegeCount", initialCount+1, f.Query.CountPrivilegeGroupPrivileges())
			} else {
				assertEqual(t, "PrivilegeGroupPrivilegeCount", initialCount, f.Query.CountPrivilegeGroupPrivileges())
			}
		})
	}
}

func TestPermissionAdminService_HasPrivilege(t *testing.T) {
	type input struct {
		PrivilegeGroup string
		Privilege      string
	}
	type expected struct {
		success   bool
		errorCode int
		isAllowed bool
	}
	type testCase struct {
		name          string
		input         input
		expected      expected
		cancelQuery   bool
		cacheBehavior bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, "Read", "CachedRead")
	f.SeedPrivilegeGroup(t, fixture.PrivilegeGroupRow{Code: "CacheGroup", Description: "Cache test"})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "CacheGroup",
		Privilege:          "CachedRead",
	})

	tests := []testCase{
		{
			name:        "returns an internal error when loading the permission map fails",
			input:       input{PrivilegeGroup: permissionAdminGroup, Privilege: "Read"},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty privilege group",
			input:    input{Privilege: "Read"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty privilege code",
			input:    input{PrivilegeGroup: permissionAdminGroup},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "allows a granted privilege",
			input:    input{PrivilegeGroup: permissionAdminGroup, Privilege: "Read"},
			expected: expected{success: true, isAllowed: true},
		},
		{
			name:     "denies a privilege that is not granted",
			input:    input{PrivilegeGroup: permissionAdminGroup, Privilege: "Delete"},
			expected: expected{success: true},
		},
		{
			name:     "denies an unknown group",
			input:    input{PrivilegeGroup: "Unknown", Privilege: "Read"},
			expected: expected{success: true},
		},
		{
			name:          "serves a cached decision even after its database row changes",
			input:         input{PrivilegeGroup: "CacheGroup", Privilege: "CachedRead"},
			expected:      expected{success: true, isAllowed: true},
			cacheBehavior: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			got := f.Service.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
				Trace:          fixture.TestTrace(),
				PrivilegeGroup: tt.input.PrivilegeGroup,
				Privilege:      tt.input.Privilege,
			})
			assertEqual(t, "HasPrivilege() success", tt.expected.success, got.Success)
			assertEqual(t, "HasPrivilege() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege() allowed", tt.expected.isAllowed, got.IsAllowed)

			if tt.cacheBehavior {
				f.Query.DeletePrivilegeGroupPrivilege(tt.input.PrivilegeGroup, tt.input.Privilege)
				cached := f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
					PrivilegeGroup: tt.input.PrivilegeGroup,
					Privilege:      tt.input.Privilege,
				})
				assertTrue(t, "cached HasPrivilege() success", cached.Success)
				assertTrue(t, "cached HasPrivilege() allowed", cached.IsAllowed)

				fresh := f.NewService().HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
					PrivilegeGroup: tt.input.PrivilegeGroup,
					Privilege:      tt.input.Privilege,
				})
				assertTrue(t, "fresh HasPrivilege() success", fresh.Success)
				assertFalse(t, "fresh HasPrivilege() allowed", fresh.IsAllowed)
			}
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
		adminPrivilegeGroup string
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	f.SeedPrivilegeGroup(t, fixture.PrivilegeGroupRow{Code: permissionAdminGroup, Description: "Admin"})
	f.SeedUserPrivilegeGroup(t, 42, permissionAdminGroup)

	tests := []testCase{
		{
			name:        "returns an internal error when the repository query is canceled",
			input:       input{UserAdminId: 42},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty admin id",
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "returns the assigned privilege group",
			input:    input{UserAdminId: 42},
			expected: expected{success: true, adminPrivilegeGroup: permissionAdminGroup},
		},
		{
			name:     "returns an empty group when the admin has no assignment",
			input:    input{UserAdminId: 99},
			expected: expected{success: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			got := f.Service.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: tt.input.UserAdminId,
			})
			assertEqual(t, "GetAdminGroupPrivilege() success", tt.expected.success, got.Success)
			assertEqual(t, "GetAdminGroupPrivilege() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege() group", tt.expected.adminPrivilegeGroup, got.AdminPrivilegeGroup)
		})
	}
}

func TestPermissionAdminService_CheckAdminGroupPrivilegeExists(t *testing.T) {
	type input struct {
		AdminPrivilegeGroup string
	}
	type expected struct {
		success   bool
		errorCode int
		isExists  bool
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, permission.PVCheckAdminGroupPrivilegeExists)
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Ghost",
		Privilege:          permission.PVCheckAdminGroupPrivilegeExists,
	})
	assertTrue(t, "admin can check privilege groups", f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
		PrivilegeGroup: permissionAdminGroup,
		Privilege:      permission.PVCheckAdminGroupPrivilegeExists,
	}).IsAllowed)

	tests := []testCase{
		{
			name:        "returns an internal error when the group lookup is canceled",
			input:       input{AdminPrivilegeGroup: permissionAdminGroup},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty privilege group",
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a caller without the required privilege",
			input:    input{AdminPrivilegeGroup: "Denied"},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "returns true for an existing privilege group",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup},
			expected: expected{success: true, isExists: true},
		},
		{
			name:     "returns false when the authorized privilege group is missing",
			input:    input{AdminPrivilegeGroup: "Ghost"},
			expected: expected{success: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			got := f.Service.CheckAdminGroupPrivilegeExists(ctx, &permissionSvc.CheckAdminGroupPrivilegeExistsIn{
				Trace:               fixture.TestTrace(),
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
			})
			assertEqual(t, "CheckAdminGroupPrivilegeExists() success", tt.expected.success, got.Success)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() exists", tt.expected.isExists, got.IsExists)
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
		success   bool
		errorCode int
		listCount int
		totalRows int
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, permission.PVFilterPrivilegeGroup)
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Readers", Description: "Read-only"},
		{Code: "Writers", Description: "Write access"},
	})
	assertTrue(t, "admin can filter privilege groups", f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
		PrivilegeGroup: permissionAdminGroup,
		Privilege:      permission.PVFilterPrivilegeGroup,
	}).IsAllowed)

	tests := []testCase{
		{
			name:        "returns an internal error when the list query is canceled",
			input:       input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 1, Limit: 10},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty admin privilege group",
			input:    input{AdminUserId: 10, Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty admin id",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an invalid page",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 0, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an invalid limit",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 1},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a caller without the required privilege",
			input:    input{AdminPrivilegeGroup: "Denied", AdminUserId: 10, Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "returns the first page and total count",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 1, Limit: 2},
			expected: expected{success: true, listCount: 2, totalRows: 4},
		},
		{
			name:     "returns the last page",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 2, Limit: 2},
			expected: expected{success: true, listCount: 2, totalRows: 4},
		},
		{
			name:     "returns an empty page while preserving the total count",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 5, Limit: 1},
			expected: expected{success: true, totalRows: 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
			got := f.Service.FilterPrivilegeGroup(ctx, &permissionSvc.FilterPrivilegeGroupIn{
				Trace:               fixture.TestTrace(),
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				AdminUserId:         tt.input.AdminUserId,
				Page:                tt.input.Page,
				Limit:               tt.input.Limit,
			})
			assertEqual(t, "FilterPrivilegeGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "FilterPrivilegeGroup() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "FilterPrivilegeGroup() list count", tt.expected.listCount, len(got.List))
			assertEqual(t, "FilterPrivilegeGroup() total rows", tt.expected.totalRows, got.TotalRows)
			if tt.expected.success && tt.expected.listCount > 0 {
				for _, group := range got.List {
					assertNotEmpty(t, "PrivilegeGroup.Code", group.Code)
				}
			}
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
		success   bool
		errorCode int
		listCount int
		totalRows int
	}
	type testCase struct {
		name        string
		input       input
		expected    expected
		cancelQuery bool
	}

	f := fixture.NewPermissionFixture(t)
	seedPermissionAdmin(t, f, permission.PVFilterPrivilege)
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Target", Description: "Target"},
		{Code: "Other", Description: "Other"},
	})
	f.SeedPrivilegeGroupPrivileges(t, []fixture.PrivilegeGroupPrivilegeRow{
		{PrivilegeGroupCode: "Target", Privilege: "Read"},
		{PrivilegeGroupCode: "Target", Privilege: "Write"},
		{PrivilegeGroupCode: "Other", Privilege: "Delete"},
	})
	assertTrue(t, "admin can filter group privileges", f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
		PrivilegeGroup: permissionAdminGroup,
		Privilege:      permission.PVFilterPrivilege,
	}).IsAllowed)

	tests := []testCase{
		{
			name:        "returns an internal error when the list query is canceled",
			input:       input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 10},
			expected:    expected{errorCode: http.StatusInternalServerError},
			cancelQuery: true,
		},
		{
			name:     "rejects an empty admin privilege group",
			input:    input{AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty admin id",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, PrivilegeGroup: "Target", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty privilege group",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an invalid page",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, PrivilegeGroup: "Target", Limit: 10},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an invalid limit",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, PrivilegeGroup: "Target", Page: 1},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a caller without the required privilege",
			input:    input{AdminPrivilegeGroup: "Denied", AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 10},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "returns the first page of privileges assigned to the requested group",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 1},
			expected: expected{success: true, listCount: 1, totalRows: 2},
		},
		{
			name:     "returns the remaining privilege on the last page",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, PrivilegeGroup: "Target", Page: 2, Limit: 1},
			expected: expected{success: true, listCount: 1, totalRows: 2},
		},
		{
			name:     "returns no rows and a zero total for an empty group",
			input:    input{AdminPrivilegeGroup: permissionAdminGroup, AdminUserId: 10, PrivilegeGroup: "Empty", Page: 1, Limit: 10},
			expected: expected{success: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelQuery {
				ctx = cancelledContext()
			}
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
			assertEqual(t, "FilterPrivilegeGroupPrivileges() list count", tt.expected.listCount, len(got.List))
			assertEqual(t, "FilterPrivilegeGroupPrivileges() total rows", tt.expected.totalRows, got.TotalRows)
			for _, privilege := range got.List {
				assertEqual(t, "PrivilegeGroupPrivilege.PrivilegeGroupCode", tt.input.PrivilegeGroup, privilege.PrivilegeGroupCode)
			}
		})
	}
}
