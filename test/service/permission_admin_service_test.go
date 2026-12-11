package service_test

import (
	"context"
	"net/http"
	"template-go/data/model"
	"template-go/modules/permission/permission"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/test/fixture"
	"testing"
	"time"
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
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | Denied          |
	// +---------+-----------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "Existing", Description: "Already present"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVInsertPrivilegeGroup,
	})

	tests := []testCase{
		{
			name:      "rejects a canceled context",
			input:     input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "Canceled"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty UserAdminId",
			input:    input{AdminPrivilegeGroup: "Admin", PrivilegeGroup: "New"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId empty"},
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{UserAdminId: 10, PrivilegeGroup: "New"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup empty"},
		},
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "NewPrivilegeGroup empty"},
		},
		{
			name:     "forbids an admin group without the privilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Denied", PrivilegeGroup: "New"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "inserts a privilege group with its description",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "New", Description: "New description"},
			expected: expected{success: true},
		},
		{
			// TODO(bug): privilege_groups.code has no unique constraint, so the duplicate insert currently succeeds.
			name:     "currently inserts a duplicate privilege group code",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", PrivilegeGroup: "Existing", Description: "Changed description"},
			expected: expected{success: true},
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

			initGroupCount := f.Query.CountPrivilegeGroups()
			initNewGroupCount := f.Query.CountPrivilegeGroupsByCode(tt.input.PrivilegeGroup)
			var initExisting *model.PrivilegeGroup
			if tt.input.PrivilegeGroup == "Existing" {
				initExisting = f.Query.FindPrivilegeGroupByCode("Existing")
			}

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

			latestGroupCount := f.Query.CountPrivilegeGroups()
			latestNewGroupCount := f.Query.CountPrivilegeGroupsByCode(tt.input.PrivilegeGroup)
			if tt.expected.success {
				assertEqual(t, "InsertNewPrivilegeGroup() group count", initGroupCount+1, latestGroupCount)
				if tt.input.PrivilegeGroup == "Existing" {
					assertEqual(t, "InsertNewPrivilegeGroup() duplicate group count", int64(2), latestNewGroupCount)
				} else {
					assertEqual(t, "InsertNewPrivilegeGroup() inserted group count", int64(1), latestNewGroupCount)
					inserted := f.Query.FindPrivilegeGroupByCode(tt.input.PrivilegeGroup)
					assertEqual(t, "InsertNewPrivilegeGroup() description", tt.input.Description, inserted.Description)
				}
			} else {
				assertEqual(t, "InsertNewPrivilegeGroup() group count", initGroupCount, latestGroupCount)
				assertEqual(t, "InsertNewPrivilegeGroup() group rows", initNewGroupCount, latestNewGroupCount)
				if initExisting != nil {
					latestExisting := f.Query.FindPrivilegeGroupByCode("Existing")
					assertEqual(t, "InsertNewPrivilegeGroup() existing description", initExisting.Description, latestExisting.Description)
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
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | Target          |
	// +---------+-----------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "Target", Description: "Privileges assigned here"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVAssignPrivilegeToGroup,
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Target",
		Privilege:          "ExistingPrivilege",
	})

	// Keep cache-dependent checks before privilege changes; the successful assignment below invalidates the shared service cache.
	tests := []testCase{
		{
			name:      "rejects a canceled context",
			input:     input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetPrivilegeGroup: "Target", PrivilegeCode: "CanceledPrivilege"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{UserAdminId: 10, TargetPrivilegeGroup: "Target", PrivilegeCode: "NewPrivilege"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup empty"},
		},
		{
			name:     "rejects empty UserAdminId",
			input:    input{AdminPrivilegeGroup: "Admin", TargetPrivilegeGroup: "Target", PrivilegeCode: "NewPrivilege"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId empty"},
		},
		{
			name:     "rejects empty PrivilegeCode",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetPrivilegeGroup: "Target"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeCode empty"},
		},
		{
			name:     "rejects empty TargetPrivilegeGroup",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", PrivilegeCode: "NewPrivilege"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "TargetPrivilegeGroup empty"},
		},
		{
			name:     "rejects an admin group without the privilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Denied", TargetPrivilegeGroup: "Target", PrivilegeCode: "NewPrivilege"},
			expected: expected{errorCode: http.StatusUnauthorized, errorMessage: "Unauthorized"},
		},
		{
			name:     "rejects a target group that does not exist",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetPrivilegeGroup: "Missing", PrivilegeCode: "NewPrivilege"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup doesn't exist"},
		},
		{
			name:     "assigns a privilege and exposes it through HasPrivilege",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetPrivilegeGroup: "Target", PrivilegeCode: "NewPrivilege"},
			expected: expected{success: true},
		},
		{
			name:     "assigning the same privilege twice succeeds",
			input:    input{UserAdminId: 10, AdminPrivilegeGroup: "Admin", TargetPrivilegeGroup: "Target", PrivilegeCode: "NewPrivilege"},
			expected: expected{success: true},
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

			initPrivilegeCount := f.Query.CountPrivilegeGroupPrivileges()
			initTargetPrivileges := f.Query.FindPrivilegeGroupPrivileges("Target")
			initTargetCodes := make([]string, len(initTargetPrivileges))
			for index, row := range initTargetPrivileges {
				initTargetCodes[index] = row.Privilege
			}

			got := f.Service.AssignPrivilegeToGroup(ctx, &permissionSvc.AssignPrivilegeToGroupIn{
				Trace:                fixture.TestTrace(),
				UserAdminId:          tt.input.UserAdminId,
				AdminPrivilegeGroup:  tt.input.AdminPrivilegeGroup,
				TargetPrivilegeGroup: tt.input.TargetPrivilegeGroup,
				PrivilegeCode:        tt.input.PrivilegeCode,
			})
			assertEqual(t, "AssignPrivilegeToGroup() success", tt.expected.success, got.Success)
			assertEqual(t, "AssignPrivilegeToGroup() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "AssignPrivilegeToGroup() error message", tt.expected.errorMessage, got.ErrorMessage)

			latestPrivilegeCount := f.Query.CountPrivilegeGroupPrivileges()
			latestTargetPrivileges := f.Query.FindPrivilegeGroupPrivileges("Target")
			latestTargetCodes := make([]string, len(latestTargetPrivileges))
			for index, row := range latestTargetPrivileges {
				latestTargetCodes[index] = row.Privilege
			}
			if tt.expected.success {
				assertEqual(t, "AssignPrivilegeToGroup() privilege count", initPrivilegeCount+1, latestPrivilegeCount)
				assertEqual(t, "AssignPrivilegeToGroup() target privilege count", len(initTargetCodes)+1, len(latestTargetCodes))
				assertEqual(t, "AssignPrivilegeToGroup() inserted privilege", tt.input.PrivilegeCode, latestTargetCodes[len(latestTargetCodes)-1])
			} else {
				assertEqual(t, "AssignPrivilegeToGroup() privilege count", initPrivilegeCount, latestPrivilegeCount)
				assertEqual(t, "AssignPrivilegeToGroup() target privileges", initTargetCodes, latestTargetCodes)
			}

			if tt.name == "assigns a privilege and exposes it through HasPrivilege" {
				visible := false
				deadline := time.Now().Add(time.Second)
				timeout := time.NewTimer(time.Until(deadline))
				ticker := time.NewTicker(10 * time.Millisecond)
				defer timeout.Stop()
				defer ticker.Stop()
			polling:
				for !visible {
					hasPrivilege := f.Service.HasPrivilege(context.Background(), &permissionSvc.HasPrivilegeIn{
						Trace:          fixture.TestTrace(),
						PrivilegeGroup: tt.input.TargetPrivilegeGroup,
						Privilege:      tt.input.PrivilegeCode,
					})
					visible = hasPrivilege.Success && hasPrivilege.IsAllowed
					if visible {
						break
					}
					select {
					case <-ticker.C:
					case <-timeout.C:
						break polling
					}
				}

				assertTrue(t, "AssignPrivilegeToGroup() assigned privilege visible", visible)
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
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Allowed         |
	// | 2       | Empty           |
	// +---------+-----------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Allowed", Description: "Has a privilege"},
		{Code: "Empty", Description: "Has no privileges"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Allowed",
		Privilege:          "ReadRecords",
	})

	tests := []testCase{
		{
			name:      "rejects a canceled context",
			input:     input{PrivilegeGroup: "Allowed", Privilege: "ReadRecords"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{Privilege: "ReadRecords"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty Privilege",
			input:    input{PrivilegeGroup: "Allowed"},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Privilege Empty"},
		},
		{
			name:     "allows a privilege granted to the group",
			input:    input{PrivilegeGroup: "Allowed", Privilege: "ReadRecords"},
			expected: expected{success: true, isAllowed: true},
		},
		{
			name:     "returns false when the group lacks the privilege",
			input:    input{PrivilegeGroup: "Empty", Privilege: "ReadRecords"},
			expected: expected{success: true},
		},
		{
			name:     "returns false for an unknown group",
			input:    input{PrivilegeGroup: "Unknown", Privilege: "ReadRecords"},
			expected: expected{success: true},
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

			initGroupCount := f.Query.CountPrivilegeGroups()
			initPrivilegeCount := f.Query.CountPrivilegeGroupPrivileges()
			initUserPrivilegeGroups := f.Query.GetAllUserPrivilegeGroup()

			got := f.Service.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
				Trace:          fixture.TestTrace(),
				PrivilegeGroup: tt.input.PrivilegeGroup,
				Privilege:      tt.input.Privilege,
			})
			assertEqual(t, "HasPrivilege() success", tt.expected.success, got.Success)
			assertEqual(t, "HasPrivilege() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "HasPrivilege() allowed", tt.expected.isAllowed, got.IsAllowed)

			assertEqual(t, "HasPrivilege() group count", initGroupCount, f.Query.CountPrivilegeGroups())
			assertEqual(t, "HasPrivilege() privilege count", initPrivilegeCount, f.Query.CountPrivilegeGroupPrivileges())
			assertEqual(t, "HasPrivilege() user privilege groups", initUserPrivilegeGroups, f.Query.GetAllUserPrivilegeGroup())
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
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | unassigned      |
	// +---------+-----------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
	})
	f.SeedUserPrivilegeGroup(t, 1, "Admin")

	tests := []testCase{
		{
			name:      "rejects a canceled context",
			input:     input{UserAdminId: 1},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty UserAdminId",
			input:    input{},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "UserAdminId Empty"},
		},
		{
			name:     "gets the user's privilege group",
			input:    input{UserAdminId: 1},
			expected: expected{success: true, adminPrivilegeGroup: "Admin"},
		},
		{
			name:     "returns an empty group when the user has no group",
			input:    input{UserAdminId: 2},
			expected: expected{success: true},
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

			got := f.Service.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: tt.input.UserAdminId,
			})
			assertEqual(t, "GetAdminGroupPrivilege() success", tt.expected.success, got.Success)
			assertEqual(t, "GetAdminGroupPrivilege() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "GetAdminGroupPrivilege() admin privilege group", tt.expected.adminPrivilegeGroup, got.AdminPrivilegeGroup)

			assertEqual(t, "GetAdminGroupPrivilege() user privilege groups", initUserPrivilegeGroups, f.Query.GetAllUserPrivilegeGroup())
		})
	}
}

func TestPermissionAdminService_CheckAdminGroupPrivilegeExists(t *testing.T) {
	type input struct {
		AdminPrivilegeGroup string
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
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | Denied          |
	// +---------+-----------------+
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
			name:      "rejects a canceled context",
			input:     input{AdminPrivilegeGroup: "Admin"},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup Empty"},
		},
		{
			name:     "forbids an admin group without the privilege",
			input:    input{AdminPrivilegeGroup: "Denied"},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "confirms that the admin group exists",
			input:    input{AdminPrivilegeGroup: "Admin"},
			expected: expected{success: true, isExists: true},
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

			initGroupCount := f.Query.CountPrivilegeGroups()
			initPrivilegeCount := f.Query.CountPrivilegeGroupPrivileges()

			got := f.Service.CheckAdminGroupPrivilegeExists(ctx, &permissionSvc.CheckAdminGroupPrivilegeExistsIn{
				Trace:               fixture.TestTrace(),
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
			})
			assertEqual(t, "CheckAdminGroupPrivilegeExists() success", tt.expected.success, got.Success)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() error message", tt.expected.errorMessage, got.ErrorMessage)
			assertEqual(t, "CheckAdminGroupPrivilegeExists() exists", tt.expected.isExists, got.IsExists)

			assertEqual(t, "CheckAdminGroupPrivilegeExists() group count", initGroupCount, f.Query.CountPrivilegeGroups())
			assertEqual(t, "CheckAdminGroupPrivilegeExists() privilege count", initPrivilegeCount, f.Query.CountPrivilegeGroupPrivileges())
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
		codes        []string
		totalRows    int
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | Denied          |
	// +---------+-----------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "Alpha", Description: "First page"},
		{Code: "Beta", Description: "First page"},
		{Code: "Gamma", Description: "Last page"},
		{Code: "Delta", Description: "Last page"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVFilterPrivilegeGroup,
	})

	tests := []testCase{
		{
			name:      "rejects a canceled context",
			input:     input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 1, Limit: 2},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{AdminUserId: 10, Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty AdminUserId",
			input:    input{AdminPrivilegeGroup: "Admin", Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminUserId Empty"},
		},
		{
			name:     "rejects Page zero",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 0, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Page Empty"},
		},
		{
			name:     "rejects a negative Page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: -1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Page Empty"},
		},
		{
			name:     "rejects Limit zero",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 1, Limit: 0},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Limit Empty"},
		},
		{
			name:     "rejects a negative Limit",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 1, Limit: -1},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Limit Empty"},
		},
		{
			name:     "forbids an admin group without the privilege",
			input:    input{AdminPrivilegeGroup: "Denied", AdminUserId: 10, Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "returns the first page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 1, Limit: 2},
			expected: expected{success: true, codes: []string{"Admin", "Denied"}, totalRows: 6},
		},
		{
			name:     "returns the last page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 3, Limit: 2},
			expected: expected{success: true, codes: []string{"Gamma", "Delta"}, totalRows: 6},
		},
		{
			name:     "returns an empty page beyond the end with the total row count",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 4, Limit: 2},
			expected: expected{success: true, totalRows: 6},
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

			initGroupCount := f.Query.CountPrivilegeGroups()
			initPrivilegeCount := f.Query.CountPrivilegeGroupPrivileges()
			initUserPrivilegeGroups := f.Query.GetAllUserPrivilegeGroup()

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

			var gotCodes []string
			for _, group := range got.List {
				gotCodes = append(gotCodes, group.Code)
			}
			assertEqual(t, "FilterPrivilegeGroup() privilege group codes", tt.expected.codes, gotCodes)
			assertEqual(t, "FilterPrivilegeGroup() total rows", tt.expected.totalRows, got.TotalRows)

			assertEqual(t, "FilterPrivilegeGroup() group count", initGroupCount, f.Query.CountPrivilegeGroups())
			assertEqual(t, "FilterPrivilegeGroup() privilege count", initPrivilegeCount, f.Query.CountPrivilegeGroupPrivileges())
			assertEqual(t, "FilterPrivilegeGroup() user privilege groups", initUserPrivilegeGroups, f.Query.GetAllUserPrivilegeGroup())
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
		privileges   []string
		totalRows    int
	}
	type testCase struct {
		name      string
		input     input
		expected  expected
		cancelCtx bool
	}

	f := fixture.NewPermissionFixture(t)
	// +---------+-----------------+
	// | User ID | Privilege group |
	// +---------+-----------------+
	// | 1       | Admin           |
	// | 2       | Denied          |
	// +---------+-----------------+
	f.SeedPrivilegeGroups(t, []fixture.PrivilegeGroupRow{
		{Code: "Admin", Description: "Permission administrator"},
		{Code: "Denied", Description: "No permissions"},
		{Code: "Target", Description: "Privilege list"},
	})
	f.SeedPrivilegeGroupPrivilege(t, fixture.PrivilegeGroupPrivilegeRow{
		PrivilegeGroupCode: "Admin",
		Privilege:          permission.PVFilterPrivilege,
	})
	f.SeedPrivilegeGroupPrivileges(t, []fixture.PrivilegeGroupPrivilegeRow{
		{PrivilegeGroupCode: "Target", Privilege: "CreateRecords"},
		{PrivilegeGroupCode: "Target", Privilege: "ReadRecords"},
		{PrivilegeGroupCode: "Target", Privilege: "UpdateRecords"},
	})

	tests := []testCase{
		{
			name:      "rejects a canceled context",
			input:     input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 2},
			expected:  expected{errorCode: 499, errorMessage: "request canceled"},
			cancelCtx: true,
		},
		{
			name:     "rejects empty AdminPrivilegeGroup",
			input:    input{AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminPrivilegeGroup Empty"},
		},
		{
			name:     "rejects empty AdminUserId",
			input:    input{AdminPrivilegeGroup: "Admin", PrivilegeGroup: "Target", Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "AdminUserId Empty"},
		},
		{
			name:     "rejects empty PrivilegeGroup",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "PrivilegeGroup Empty"},
		},
		{
			name:     "rejects Page zero",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 0, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Page Empty"},
		},
		{
			name:     "rejects a negative Page",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: -1, Limit: 2},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Page Empty"},
		},
		{
			name:     "rejects Limit zero",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 0},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Limit Empty"},
		},
		{
			name:     "rejects a negative Limit",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: -1},
			expected: expected{errorCode: http.StatusBadRequest, errorMessage: "Limit Empty"},
		},
		{
			name:     "forbids an admin group without the privilege",
			input:    input{AdminPrivilegeGroup: "Denied", AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 2},
			expected: expected{errorCode: http.StatusForbidden, errorMessage: "User has no permission"},
		},
		{
			name:     "returns the first page of group privileges",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 1, Limit: 2},
			expected: expected{success: true, privileges: []string{"CreateRecords", "ReadRecords"}, totalRows: 3},
		},
		{
			name:     "returns the last page of group privileges",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 2, Limit: 2},
			expected: expected{success: true, privileges: []string{"UpdateRecords"}, totalRows: 3},
		},
		{
			name:     "returns an empty page beyond the end with the total row count",
			input:    input{AdminPrivilegeGroup: "Admin", AdminUserId: 10, PrivilegeGroup: "Target", Page: 3, Limit: 2},
			expected: expected{success: true, totalRows: 3},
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

			initGroupCount := f.Query.CountPrivilegeGroups()
			initPrivilegeCount := f.Query.CountPrivilegeGroupPrivileges()
			initUserPrivilegeGroups := f.Query.GetAllUserPrivilegeGroup()
			initTargetRows := f.Query.FindPrivilegeGroupPrivileges("Target")
			initTargetPrivileges := make([]string, len(initTargetRows))
			for index, row := range initTargetRows {
				initTargetPrivileges[index] = row.Privilege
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
			assertEqual(t, "FilterPrivilegeGroupPrivileges() error message", tt.expected.errorMessage, got.ErrorMessage)

			var gotPrivileges []string
			for _, row := range got.List {
				gotPrivileges = append(gotPrivileges, row.Privilege)
			}
			assertEqual(t, "FilterPrivilegeGroupPrivileges() privileges", tt.expected.privileges, gotPrivileges)
			assertEqual(t, "FilterPrivilegeGroupPrivileges() total rows", tt.expected.totalRows, got.TotalRows)

			assertEqual(t, "FilterPrivilegeGroupPrivileges() group count", initGroupCount, f.Query.CountPrivilegeGroups())
			assertEqual(t, "FilterPrivilegeGroupPrivileges() privilege count", initPrivilegeCount, f.Query.CountPrivilegeGroupPrivileges())
			assertEqual(t, "FilterPrivilegeGroupPrivileges() user privilege groups", initUserPrivilegeGroups, f.Query.GetAllUserPrivilegeGroup())
			latestTargetRows := f.Query.FindPrivilegeGroupPrivileges("Target")
			latestTargetPrivileges := make([]string, len(latestTargetRows))
			for index, row := range latestTargetRows {
				latestTargetPrivileges[index] = row.Privilege
			}
			assertEqual(t, "FilterPrivilegeGroupPrivileges() target privileges", initTargetPrivileges, latestTargetPrivileges)
		})
	}
}
