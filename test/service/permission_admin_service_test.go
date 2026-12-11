package service_test

import (
	"context"
	"net/http"
	"template-go/data/model"
	"template-go/modules/permission/permission"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/test/fixture"
	"testing"
)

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
	// +---------+------------------+
	// | User ID | Privilege group |
	// +---------+------------------+
	// | 1       | OldGroup        |
	// | 2       | OldGroup        |
	// | 3       | OldGroup        |
	// | 4       | OldGroup        |
	// | 5       | OldGroup        |
	// | 6       | unassigned      |
	// +---------+------------------+
	f.SeedUserPrivilegeGroup(t, 1, "OldGroup")
	f.SeedUserPrivilegeGroup(t, 2, "OldGroup")
	f.SeedUserPrivilegeGroup(t, 3, "OldGroup")
	f.SeedUserPrivilegeGroup(t, 4, "OldGroup")
	f.SeedUserPrivilegeGroup(t, 5, "OldGroup")

	tests := []testCase{
		{
			name:  "updates an existing user privilege group",
			input: input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 4, NewPrivilegeGroup: "NewGroup"},
			expected: expected{
				success: true,
			},
		},
		{
			name:     "assigning the same group succeeds",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 3, NewPrivilegeGroup: "OldGroup"},
			expected: expected{success: true},
		},
		{
			name:     "inserts a privilege group for an unassigned user",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 6, NewPrivilegeGroup: "NewGroup"},
			expected: expected{success: true},
		},
		{
			name:     "rejects empty UserAdminId",
			input:    input{UserAdminId: 0, AdminPrivilegeGroup: "Admin", TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId empty"},
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "", TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup empty"},
		},
		{
			name:     "rejects empty TargetUserID",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 0, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "TargetUserID empty"},
		},
		{
			name:     "rejects empty NewPrivilegeGroup",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 1, NewPrivilegeGroup: ""},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "NewPrivilegeGroup empty"},
		},
		{
			name:     "forbids an admin group without the privilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Denied", TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "forbids an admin group that doesn't exist",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Ghost", TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "rejects a new privilege group that doesn't exist",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 2, NewPrivilegeGroup: "Ghost"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup doesn't exist"},
		},
		{
			name:      "rejects, Context cancelled",
			input:     input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetUserID: 1, NewPrivilegeGroup: "NewGroup"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			initUserPrivilegeGroups := f.Query.GetAllUserPrivilegeGroup()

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

			latestUserPrivilegeGroups := f.Query.GetAllUserPrivilegeGroup()
			if tt.expected.success {
				initUserPrivilegeGroups[uint(tt.input.TargetUserID)] = &model.UserPrivilegeGroup{
					UserID:             uint(tt.input.TargetUserID),
					PrivilegeGroupCode: tt.input.NewPrivilegeGroup,
				}
			}

			for userId, privilegeGroup := range latestUserPrivilegeGroups {
				assertEqual(t, "ChangeAdminPrivilegeRole() Privilege group expected", initUserPrivilegeGroups[userId], privilegeGroup)
			}

			return
		})
	}
}
