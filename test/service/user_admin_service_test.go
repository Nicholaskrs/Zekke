package service_test

import (
	"context"
	"maps"
	"net/http"
	"strings"
	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/base/dto"
	"template-go/base/helpers"
	"template-go/data/model"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/modules/user/permission"
	userSvc "template-go/modules/user/svc"
	"template-go/test/fixture"
	"testing"
	"time"
)

func TestUserAdminService_RegisterNewAdmin(t *testing.T) {
	type input struct {
		UserAdminId         int
		AdminPrivilegeGroup string
		Username            string
		Email               string
		Password            string
		FullName            string
		PrivilegeGroup      string
	}
	type expected struct {
		success          bool
		errorCode        int
		assignCalls      int
		privilegeCalls   int
		groupExistsCalls int
	}

	type testCase struct {
		name                      string
		input                     input
		expected                  expected
		privilegeExistsMock       *permissionSvc.CheckAdminGroupPrivilegeExistsOut
		hasPrivilegeMock          *permissionSvc.HasPrivilegeOut
		changeAdminPermissionMock *permissionSvc.ChangeAdminPrivilegeRoleOut
	}

	// The fixture (DB) is intentionally shared across subtests, and subtests must
	// stay sequential (no t.Parallel inside t.Run). Mock call counts are local per subtest.
	f := fixture.NewUserFixture(t)

	// +--------------+-----------------+-------+
	// | Username     | Email           | Role  |
	// +--------------+-----------------+-------+
	// | taken        | taken@yahoo.com | User  |
	// | other-user   | taken@gmail.com | User  |
	// | caller-admin | {randomized}    | Admin |
	// +--------------+-----------------+-------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "taken", Email: "taken@yahoo.com"},
		{Username: "other-user", Email: "taken@gmail.com"},
		{Username: "caller-admin", Role: "Admin"},
	})
	callerID := int(seedUsers[2].ID)

	// Default value for mock value.
	defaultPrivilegeExistsMock := func() *permissionSvc.CheckAdminGroupPrivilegeExistsOut {
		return &permissionSvc.CheckAdminGroupPrivilegeExistsOut{
			BaseOut: dto.BaseOut{
				Success:      true,
				ErrorMessage: "",
				ErrorCode:    0,
			},
			IsExists: true,
		}
	}
	defaultHasPrivilegeMock := func() *permissionSvc.HasPrivilegeOut {
		return &permissionSvc.HasPrivilegeOut{
			BaseOut: dto.BaseOut{
				Success:      true,
				ErrorMessage: "",
				ErrorCode:    0,
			},
			IsAllowed: true,
		}
	}
	defaultChangeAdminPermissionMock := func() *permissionSvc.ChangeAdminPrivilegeRoleOut {
		return &permissionSvc.ChangeAdminPrivilegeRoleOut{
			BaseOut: dto.BaseOut{
				Success:      true,
				ErrorMessage: "",
				ErrorCode:    0,
			},
		}
	}

	tests := []testCase{
		{
			name: "registers admin and assigns requested group",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin",
				Email:               "new-admin@gmail.com",
				Password:            "helloWorld",
				FullName:            "John Smith",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          true,
				assignCalls:      1,
				privilegeCalls:   1,
				groupExistsCalls: 1,
				errorCode:        0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "UserAdminId Empty",
			input: input{
				UserAdminId:         0,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "AdminPrivilegeGroup Empty",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "AdminPrivilegeGroup Username Empty",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "AdminPrivilegeGroup Email Empty",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "newadmin2",
				Email:               "",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "AdminPrivilegeGroup Password Empty",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "newadmin2",
				Email:               "new-admin2@gmail.com",
				Password:            "",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "AdminPrivilegeGroup Fullname Empty",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "newadmin2",
				Email:               "new-admin2@gmail.com",
				Password:            "asdasdasd",
				FullName:            "",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "AdminPrivilegeGroup PrivilegeGroup Empty",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "newadmin2",
				Email:               "new-admin2@gmail.com",
				Password:            "asdasdasd",
				FullName:            "John Smith",
				PrivilegeGroup:      "",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "rejects a privilege group that does not exist",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				groupExistsCalls: 1,
				privilegeCalls:   0,
			},
			privilegeExistsMock: fixture.Modify(defaultPrivilegeExistsMock, func(out *permissionSvc.CheckAdminGroupPrivilegeExistsOut) {
				out.IsExists = false
			}),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "check privilege exists failing",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusInternalServerError,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 1,
			},
			privilegeExistsMock: fixture.Modify(defaultPrivilegeExistsMock, func(out *permissionSvc.CheckAdminGroupPrivilegeExistsOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "rejects caller without registration privilege",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				errorCode:        http.StatusForbidden,
				assignCalls:      0,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock: defaultPrivilegeExistsMock(),
			hasPrivilegeMock: fixture.Modify(defaultHasPrivilegeMock, func(out *permissionSvc.HasPrivilegeOut) {
				out.IsAllowed = false
			}),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "fail when checking privilege failing",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				errorCode:        http.StatusInternalServerError,
				assignCalls:      0,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock: defaultPrivilegeExistsMock(),
			hasPrivilegeMock: fixture.Modify(defaultHasPrivilegeMock, func(out *permissionSvc.HasPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "fail when change permission failing",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin2",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusInternalServerError,
				assignCalls:      1,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock: defaultPrivilegeExistsMock(),
			hasPrivilegeMock:    defaultHasPrivilegeMock(),
			changeAdminPermissionMock: fixture.Modify(defaultChangeAdminPermissionMock, func(out *permissionSvc.ChangeAdminPrivilegeRoleOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name: "rejects duplicate username",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "taken",
				Email:               "new-admin2@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "rejects duplicate email",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "brand-new-user",
				Email:               "taken@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "rejects username registered by an earlier successful case",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "new-admin",
				Email:               "different@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "whitespace-only username",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "   ",
				Email:               "ws@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   0,
				groupExistsCalls: 0,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "rejects duplicate username with different case",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "TAKEN",
				Email:               "case@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusBadRequest,
				assignCalls:      0,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock:       defaultPrivilegeExistsMock(),
			hasPrivilegeMock:          defaultHasPrivilegeMock(),
			changeAdminPermissionMock: defaultChangeAdminPermissionMock(),
		},
		{
			name: "fails and creates no user when assigning the privilege group fails",
			input: input{
				UserAdminId:         callerID,
				AdminPrivilegeGroup: "SuperAdmin",
				Username:            "assign-fail",
				Email:               "assign-fail@gmail.com",
				Password:            "helloWorld2",
				FullName:            "John Smith2",
				PrivilegeGroup:      "Auditor",
			},
			expected: expected{
				success:          false,
				errorCode:        http.StatusInternalServerError,
				assignCalls:      1,
				privilegeCalls:   1,
				groupExistsCalls: 1,
			},
			privilegeExistsMock: defaultPrivilegeExistsMock(),
			hasPrivilegeMock:    defaultHasPrivilegeMock(),
			changeAdminPermissionMock: fixture.Modify(defaultChangeAdminPermissionMock, func(out *permissionSvc.ChangeAdminPrivilegeRoleOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var existsCalls, hasPrivCalls, assignCalls int

			f.PermissionService.CheckAdminGroupPrivilegeExistsFunc = func(ctx context.Context, in *permissionSvc.CheckAdminGroupPrivilegeExistsIn) *permissionSvc.CheckAdminGroupPrivilegeExistsOut {
				assertEqual(t, "PermissionMockInput", in.AdminPrivilegeGroup, tt.input.AdminPrivilegeGroup)
				assertEqual(t, "PermissionMockInput", in.PrivilegeGroup, tt.input.PrivilegeGroup)
				existsCalls++
				return tt.privilegeExistsMock
			}
			f.PermissionService.HasPrivilegeFunc = func(ctx context.Context, in *permissionSvc.HasPrivilegeIn) *permissionSvc.HasPrivilegeOut {
				assertEqual(t, "HasPrivilegeMockInput", in.PrivilegeGroup, tt.input.AdminPrivilegeGroup)
				assertEqual(t, "HasPrivilegeMockInput", in.Privilege, permission.PVRegisterAdminUser)
				hasPrivCalls++
				return tt.hasPrivilegeMock
			}
			f.PermissionService.ChangeAdminPrivilegeRoleFunc = func(ctx context.Context, in *permissionSvc.ChangeAdminPrivilegeRoleIn) *permissionSvc.ChangeAdminPrivilegeRoleOut {
				assertEqual(t, "ChangeAdminPrivilegeMockInput", in.AdminPrivilegeGroup, tt.input.AdminPrivilegeGroup)
				assertEqual(t, "ChangeAdminPrivilegeMockInput", in.NewPrivilegeGroup, tt.input.PrivilegeGroup)
				assertEqual(t, "ChangeAdminPrivilegeMockInput", in.UserAdminId, tt.input.UserAdminId)
				assignCalls++
				// Since target user id is newly created we just have to ensure that it's not zero.
				assertNotZero(t, "ChangeAdminPrivilegeMockInput", in.TargetUserID)
				return tt.changeAdminPermissionMock
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.AdminService.RegisterNewAdmin(context.Background(),
				&userSvc.RegisterNewAdminIn{
					Trace:               fixture.TestTrace(),
					UserAdminId:         tt.input.UserAdminId,
					AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
					Username:            tt.input.Username,
					Email:               tt.input.Email,
					Password:            tt.input.Password,
					FullName:            tt.input.FullName,
					PrivilegeGroup:      tt.input.PrivilegeGroup,
				})
			assertEqual(t, "RegisterNewAdmin() success", tt.expected.success, got.Success)
			assertEqual(t, "RegisterNewAdmin() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "ChangeAdminPrivilegeRole calls", tt.expected.assignCalls, assignCalls)
			assertEqual(t, "HasPrivilege calls", tt.expected.privilegeCalls, hasPrivCalls)
			assertEqual(t, "CheckAdminGroupPrivilegeExists calls", tt.expected.groupExistsCalls, existsCalls)

			// 3. Check everything that might have changed.
			afterUsers := f.UserQuery.GetAllUsers()
			wantUsers := maps.Clone(beforeUsers)
			if tt.expected.success == true {
				inserted := insertedRows(beforeUsers, afterUsers)
				assertEqual(t, "inserted users", 1, len(inserted))
				user := inserted[0]
				assertEqual(t, "InsertedUserId", user.ID, got.InsertedUserId)
				assertNotEmpty(t, "inserted ExternalID", user.ExternalID)
				assertEqual(t, "inserted Username", strings.ToLower(tt.input.Username), user.Username)
				assertEqual(t, "inserted Email", strings.ToLower(tt.input.Email), user.Email)
				assertTrue(t, "inserted password verifies", helpers.VerifyPassword(tt.input.Password, user.Password))
				assertEqual(t, "inserted FullName", tt.input.FullName, user.FullName)
				assertEqual(t, "inserted Role", constants.RoleAdmin, user.Role)
				assertNil(t, "inserted DeletedAt", user.DeletedAt)
				assertTimeNotBefore(t, "inserted CreatedTs", startAt, user.Timestamp.CreatedTs)
				assertTimeNotBefore(t, "inserted LastUpdatedTs", startAt, user.Timestamp.LastUpdatedTs)
				wantUsers[user.ID] = user
			}
			assertEqual(t, "users", wantUsers, afterUsers)
		})
	}
}

// parseAdminClaims verifies the signature of an access token issued by UserAdminService.
func parseAdminClaims(t *testing.T, token string) *auth.AdminClaims {
	t.Helper()
	claims, err := auth.ParseAdmin(token, testJwtSecret, testJwtIssuer)
	if err != nil {
		t.Fatalf("admin access token is invalid: %v", err)
	}
	return claims
}

func TestUserAdminService_LoginUserAdmin(t *testing.T) {
	type input struct {
		Username string
		Password string
	}
	type expected struct {
		success      bool
		errorCode    int
		privilegeGet int
		user         *model.User // the admin the credentials match
	}
	type testCase struct {
		name         string
		input        input
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// +---------------+-------+-----------+
	// | Username      | Role  | DeletedAt |
	// +---------------+-------+-----------+
	// | root          | Admin | NULL      |
	// | plain-user    | User  | NULL      |
	// | deleted-admin | Admin | NOW       |
	// +---------------+-------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "root", Email: "root@test.com", Role: "Admin", Password: "secret123"},
		{Username: "plain-user", Role: "User", Password: "secret123"},
		{Username: "deleted-admin", Role: "Admin", Password: "secret123", DeletedAt: new(helpers.TimeNow())},
	})

	defaultPrivilegeOut := func() *permissionSvc.GetAdminGroupPrivilegeOut {
		return &permissionSvc.GetAdminGroupPrivilegeOut{
			BaseOut:             dto.BaseOut{Success: true},
			AdminPrivilegeGroup: "SuperAdmin",
		}
	}

	tests := []testCase{
		{
			name:         "logs in an admin with valid credentials",
			input:        input{Username: "root", Password: "secret123"},
			expected:     expected{success: true, privilegeGet: 1, user: seedUsers[0]},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects wrong password",
			input:        input{Username: "root", Password: "wrong"},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects unknown username",
			input:        input{Username: "nobody", Password: "secret123"},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects empty credentials",
			input:        input{Username: "", Password: ""},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a non admin user",
			input:        input{Username: "plain-user", Password: "secret123"},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a soft deleted admin",
			input:        input{Username: "deleted-admin", Password: "secret123"},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:     "propagates a failing privilege lookup without issuing tokens",
			input:    input{Username: "root", Password: "secret123"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeGet: 1, user: seedUsers[0]},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:     "propagates a missing privilege group",
			input:    input{Username: "root", Password: "secret123"},
			expected: expected{errorCode: http.StatusNotFound, privilegeGet: 1, user: seedUsers[0]},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusNotFound
			}),
		},
		{
			name:     "rejects an admin without a privilege group",
			input:    input{Username: "root", Password: "secret123"},
			expected: expected{errorCode: http.StatusForbidden, privilegeGet: 1, user: seedUsers[0]},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.AdminPrivilegeGroup = ""
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", int(tt.expected.user.ID), in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.AdminService.LoginUserAdmin(context.Background(), &userSvc.LoginUserAdminIn{
				Trace:    fixture.TestTrace(),
				Username: tt.input.Username,
				Password: tt.input.Password,
			})
			assertEqual(t, "LoginUserAdmin() success", tt.expected.success, got.Success)
			assertEqual(t, "LoginUserAdmin() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)

			// 3. Check everything that might have changed.
			afterTokens := f.UserQuery.GetAllRefreshTokens()
			wantTokens := maps.Clone(beforeTokens)
			if tt.expected.success == true {
				assertEqual(t, "UserID", tt.expected.user.ID, got.UserID)
				assertEqual(t, "AdminGroupPrivilege", tt.privilegeOut.AdminPrivilegeGroup, got.AdminGroupPrivilege)
				assertEqual(t, "FullName", tt.expected.user.FullName, got.FullName)
				assertEqual(t, "Username", tt.expected.user.Username, got.Username)
				assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)

				claims := parseAdminClaims(t, got.Token)
				assertEqual(t, "claims.AdminID", tt.expected.user.ID, claims.AdminID)
				assertEqual(t, "claims.Email", tt.expected.user.Email, claims.Email)
				assertEqual(t, "claims.PrivilegeGroup", tt.privilegeOut.AdminPrivilegeGroup, claims.PrivilegeGroup)
				assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)

				// A login stores one refresh token, in a family no earlier token has.
				inserted := insertedRows(beforeTokens, afterTokens)
				assertEqual(t, "inserted refresh tokens", 1, len(inserted))
				assertNewRefreshToken(t, startAt, inserted[0], tt.expected.user.ID, got.RefreshToken)
				for _, earlier := range beforeTokens {
					assertTrue(t, "refresh token family is new", earlier.FamilyID != inserted[0].FamilyID)
				}
				wantTokens[inserted[0].ID] = inserted[0]
			} else {
				assertEqual(t, "Token", "", got.Token)
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
			}
			assertEqual(t, "refresh tokens", wantTokens, afterTokens)
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}

func TestUserAdminService_FilterUser(t *testing.T) {
	type input struct {
		Limit               int
		Page                int
		AdminPrivilegeGroup string
	}
	type expected struct {
		success        bool
		errorCode      int
		users          []*model.User
		totalRows      int
		privilegeCalls int
	}
	type testCase struct {
		name            string
		input           input
		expected        expected
		hasPrivilegeOut *permissionSvc.HasPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// +--------------+-------+--------------+
	// | Username     | Role  | Note         |
	// +--------------+-------+--------------+
	// | user-1..3    | User  | active       |
	// | deleted-user | User  | soft deleted |
	// | caller-admin | Admin | active       |
	// +--------------+-------+--------------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "user-1"},
		{Username: "user-2"},
		{Username: "user-3"},
		{Username: "deleted-user", DeletedAt: new(helpers.TimeNow())},
		{Username: "caller-admin", Role: "Admin"},
	})
	callerID := int(seedUsers[4].ID)

	defaultHasPrivilegeOut := func() *permissionSvc.HasPrivilegeOut {
		return &permissionSvc.HasPrivilegeOut{BaseOut: dto.BaseOut{Success: true}, IsAllowed: true}
	}

	tests := []testCase{
		{
			name:            "returns the first page",
			input:           input{Limit: 2, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, users: []*model.User{seedUsers[0], seedUsers[1]}, totalRows: 4, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "returns the remaining rows on the last page",
			input:           input{Limit: 2, Page: 2, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, users: []*model.User{seedUsers[2], seedUsers[4]}, totalRows: 4, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "returns everything when the limit is large and hides deleted users",
			input:           input{Limit: 100, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, users: []*model.User{seedUsers[0], seedUsers[1], seedUsers[2], seedUsers[4]}, totalRows: 4, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "page past the end is empty but keeps the total",
			input:           input{Limit: 2, Page: 5, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, users: []*model.User{}, totalRows: 4, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:     "rejects a caller without the privilege",
			input:    input{Limit: 10, Page: 1, AdminPrivilegeGroup: "Auditor"},
			expected: expected{errorCode: http.StatusForbidden, users: []*model.User{}, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.IsAllowed = false
			}),
		},
		{
			name:     "propagates a failing privilege check",
			input:    input{Limit: 10, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected: expected{errorCode: http.StatusInternalServerError, users: []*model.User{}, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.HasPrivilegeFunc = func(ctx context.Context, in *permissionSvc.HasPrivilegeIn) *permissionSvc.HasPrivilegeOut {
				assertEqual(t, "HasPrivilegeMockInput", tt.input.AdminPrivilegeGroup, in.PrivilegeGroup)
				assertEqual(t, "HasPrivilegeMockInput", permission.PVFilterUser, in.Privilege)
				privilegeCalls++
				return tt.hasPrivilegeOut
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()

			// 2. Run it.
			got := f.AdminService.FilterUser(context.Background(), &userSvc.AdminFilterUserIn{
				Trace:               fixture.TestTrace(),
				PaginateIn:          dto.PaginateIn{Limit: tt.input.Limit, Page: tt.input.Page},
				AdminUserId:         callerID,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
			})
			assertEqual(t, "FilterUser() success", tt.expected.success, got.Success)
			assertEqual(t, "FilterUser() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)
			assertEqual(t, "FilterUser() total rows", tt.expected.totalRows, got.TotalRows)
			assertEqual(t, "FilterUser() users", len(tt.expected.users), len(got.Users))
			for i := range tt.expected.users {
				assertEqual(t, "FilterUser() users data", tt.expected.users[i], got.Users[i])
			}

			// 3. Check everything that might have changed.
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}

func TestUserAdminService_DeleteUser(t *testing.T) {
	type input struct {
		UserId              int
		AdminPrivilegeGroup string
		AdminUserId         int
	}
	type expected struct {
		success        bool
		errorCode      int
		privilegeCalls int
		groupGet       int
		deletedUser    uint   // ID of the user the call soft deletes
		revokedTokens  []uint // IDs of the refresh tokens the call revokes
	}
	type testCase struct {
		name            string
		input           input
		expected        expected
		hasPrivilegeOut *permissionSvc.HasPrivilegeOut
		groupOut        *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// {{User table}}
	// +--------------+-------+-----------+
	// | Username     | Role  | DeletedAt |
	// +--------------+-------+-----------+
	// | target       | User  | NULL      |
	// | bystander    | User  | NULL      |
	// | already-gone | User  | NOW       |
	// | root-admin   | User  | NULL      |
	// | caller-admin | Admin | NULL      |
	// +--------------+-------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "target"},
		{Username: "bystander"},
		{Username: "already-gone", DeletedAt: new(helpers.TimeNow())},
		{Username: "root-admin"},
		{Username: "caller-admin", Role: "Admin"},
	})
	callerID := int(seedUsers[4].ID)

	// {{RefreshToken table}}
	// +-----------+
	// | User      |
	// +-----------+
	// | target    |
	// | target    |
	// | bystander |
	// +-----------+
	seedRefreshTokens := f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: seedUsers[0].ID},
		{UserID: seedUsers[0].ID},
		{UserID: seedUsers[1].ID},
	})

	defaultHasPrivilegeOut := func() *permissionSvc.HasPrivilegeOut {
		return &permissionSvc.HasPrivilegeOut{BaseOut: dto.BaseOut{Success: true}, IsAllowed: true}
	}
	// The target's privilege group; by default the target is not in a protected group.
	defaultGroupOut := func() *permissionSvc.GetAdminGroupPrivilegeOut {
		return &permissionSvc.GetAdminGroupPrivilegeOut{BaseOut: dto.BaseOut{Success: true}}
	}

	// Cases are sequential: "target" is only deleted by the success case.
	tests := []testCase{
		{
			name:            "rejects a zero user id before checking privilege",
			input:           input{UserId: 0, AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects a zero admin id",
			input:           input{UserId: int(seedUsers[0].ID), AdminUserId: 0, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects empty admin privilege group",
			input:           input{UserId: int(seedUsers[0].ID), AdminUserId: callerID, AdminPrivilegeGroup: ""},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects a negative user id before checking privilege",
			input:           input{UserId: -1, AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:     "rejects a caller without the privilege",
			input:    input{UserId: int(seedUsers[0].ID), AdminUserId: callerID, AdminPrivilegeGroup: "Auditor"},
			expected: expected{errorCode: http.StatusForbidden, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.IsAllowed = false
			}),
			groupOut: defaultGroupOut(),
		},
		{
			name:     "propagates a failing privilege check",
			input:    input{UserId: int(seedUsers[0].ID), AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
			groupOut: defaultGroupOut(),
		},
		{
			name:            "unknown user",
			input:           input{UserId: unknownID, AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "already deleted user",
			input:           input{UserId: int(seedUsers[2].ID), AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects deleting your own account",
			input:           input{UserId: int(seedUsers[1].ID), AdminUserId: int(seedUsers[1].ID), AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects deleting a SuperUser administrator",
			input:           input{UserId: int(seedUsers[3].ID), AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusForbidden, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut: fixture.Modify(defaultGroupOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.AdminPrivilegeGroup = constants.SuperUserPrivilegeGroup
			}),
		},
		{
			name:            "propagates a failing privilege group lookup",
			input:           input{UserId: int(seedUsers[1].ID), AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut: fixture.Modify(defaultGroupOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:  "soft deletes the user and revokes its refresh tokens",
			input: input{UserId: int(seedUsers[0].ID), AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected: expected{
				success:        true,
				privilegeCalls: 1,
				groupGet:       1,
				deletedUser:    seedUsers[0].ID,
				revokedTokens:  []uint{seedRefreshTokens[0].ID, seedRefreshTokens[1].ID},
			},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "deleting the same user again is not found",
			input:           input{UserId: int(seedUsers[0].ID), AdminUserId: callerID, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.HasPrivilegeFunc = func(ctx context.Context, in *permissionSvc.HasPrivilegeIn) *permissionSvc.HasPrivilegeOut {
				assertEqual(t, "HasPrivilegeMockInput", tt.input.AdminPrivilegeGroup, in.PrivilegeGroup)
				assertEqual(t, "HasPrivilegeMockInput", permission.PVDeleteUser, in.Privilege)
				privilegeCalls++
				return tt.hasPrivilegeOut
			}
			var groupCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", tt.input.UserId, in.UserAdminId)
				groupCalls++
				return tt.groupOut
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.AdminService.DeleteUser(context.Background(), &userSvc.AdminDeleteUserIn{
				Trace:               fixture.TestTrace(),
				AdminUserId:         tt.input.AdminUserId,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				UserId:              tt.input.UserId,
			})
			assertEqual(t, "DeleteUser() success", tt.expected.success, got.Success)
			assertEqual(t, "DeleteUser() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.groupGet, groupCalls)

			// 3. Check everything that might have changed.
			afterUsers := f.UserQuery.GetAllUsers()
			wantUsers := maps.Clone(beforeUsers)
			if tt.expected.deletedUser != 0 {
				deleted := afterUsers[tt.expected.deletedUser]
				assertTimeNotBefore(t, "DeletedAt", startAt, deleted.DeletedAt)
				user := beforeUsers[tt.expected.deletedUser]
				user.DeletedAt = deleted.DeletedAt
				wantUsers[tt.expected.deletedUser] = user
			}
			assertEqual(t, "users", wantUsers, afterUsers)

			afterTokens := f.UserQuery.GetAllRefreshTokens()
			wantTokens := maps.Clone(beforeTokens)
			for _, id := range tt.expected.revokedTokens {
				wantTokens[id] = expectRevoked(t, startAt, beforeTokens[id], afterTokens[id])
			}
			assertEqual(t, "refresh tokens", wantTokens, afterTokens)
		})
	}
}

func TestUserAdminService_Refresh(t *testing.T) {
	type expected struct {
		success       bool
		errorCode     int
		privilegeGet  int
		user          *model.User // the token's owner, when the call gets as far as its privilege group
		usedToken     uint        // ID of the token the call consumes, on success
		revokedFamily string      // family whose tokens the call revokes
	}
	type testCase struct {
		name         string
		refreshToken string
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	now := helpers.TimeNow()

	// +---------------+------------------+-------+-----------+
	// | Username      | Email            | Role  | DeletedAt |
	// +---------------+------------------+-------+-----------+
	// | admin-a       | admin-a@test.com | Admin | NULL      |
	// | admin-b       | {randomized}     | Admin | NULL      |
	// | deleted-admin | {randomized}     | Admin | NOW       |
	// | plain-user    | {randomized}     | User  | NULL      |
	// +---------------+------------------+-------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "admin-a", Email: "admin-a@test.com", Role: "Admin"},
		{Username: "admin-b", Role: "Admin"},
		{Username: "deleted-admin", Role: "Admin", DeletedAt: new(now)},
		{Username: "plain-user", Role: "User"},
	})

	defaultPrivilegeOut := func() *permissionSvc.GetAdminGroupPrivilegeOut {
		return &permissionSvc.GetAdminGroupPrivilegeOut{
			BaseOut:             dto.BaseOut{Success: true},
			AdminPrivilegeGroup: "SuperAdmin",
		}
	}

	// {{RefreshToken table}}
	// +---------------+---------------+---------+---------+
	// | Token         | User          | Family  | State   |
	// +---------------+---------------+---------+---------+
	// | valid         | admin-a       | fam-ok  | valid   |
	// | expired       | admin-a       | fam-ex  | expired |
	// | revoked       | admin-a       | fam-rv  | revoked |
	// | used          | admin-a       | fam-us  | used    |
	// | b-token       | admin-b       | fam-b   | valid   |
	// | deleted-token | deleted-admin | fam-dl  | valid   |
	// | user-token    | plain-user    | fam-us2 | valid   |
	// +---------------+---------------+---------+---------+
	seedRefreshTokens := f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: seedUsers[0].ID, Token: "valid", Family: "fam-ok"},
		{UserID: seedUsers[0].ID, Token: "expired", Family: "fam-ex", ExpireAt: now.Add(-time.Hour)},
		{UserID: seedUsers[0].ID, Token: "revoked", Family: "fam-rv", RevokedAt: new(now)},
		{UserID: seedUsers[0].ID, Token: "used", Family: "fam-us", UsedAt: new(now)},
		{UserID: seedUsers[1].ID, Token: "b-token", Family: "fam-b"},
		{UserID: seedUsers[2].ID, Token: "deleted-token", Family: "fam-dl"},
		{UserID: seedUsers[3].ID, Token: "user-token", Family: "fam-us2"},
	})

	// Cases are sequential: the replay case depends on the rotation before it, and
	// also revokes the token that rotation inserted.
	tests := []testCase{
		{
			name:         "rotates a valid refresh token",
			refreshToken: "valid",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{success: true, privilegeGet: 1, user: seedUsers[0], usedToken: seedRefreshTokens[0].ID},
		},
		{
			name:         "replaying a consumed token revokes its whole family",
			refreshToken: "valid",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden, revokedFamily: "fam-ok"},
		},
		{
			name:         "reusing a used token revokes its family",
			refreshToken: "used",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden, revokedFamily: "fam-us"},
		},
		{
			name:         "rejects an expired token",
			refreshToken: "expired",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden},
		},
		{
			name:         "rejects a revoked token",
			refreshToken: "revoked",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden},
		},
		{
			name:         "rejects an unknown token",
			refreshToken: "ghost",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects an empty token",
			refreshToken: "",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects a normal user's refresh token",
			refreshToken: "user-token",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "propagates a failing privilege lookup without consuming the token",
			refreshToken: "b-token",
			expected:     expected{errorCode: http.StatusInternalServerError, privilegeGet: 1, user: seedUsers[1]},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:         "rejects a token whose owner is soft deleted",
			refreshToken: "deleted-token",
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", int(tt.expected.user.ID), in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.AdminService.Refresh(context.Background(), &userSvc.AdminRefreshIn{
				Trace:        fixture.TestTrace(),
				RefreshToken: tt.refreshToken,
			})
			assertEqual(t, "Refresh() success", tt.expected.success, got.Success)
			assertEqual(t, "Refresh() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)

			// 3. Check everything that might have changed.
			afterTokens := f.UserQuery.GetAllRefreshTokens()
			wantTokens := maps.Clone(beforeTokens)
			for id, tk := range beforeTokens {
				if tk.FamilyID == tt.expected.revokedFamily {
					wantTokens[id] = expectRevoked(t, startAt, tk, afterTokens[id])
				}
			}
			if tt.expected.success == true {
				assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)
				claims := parseAdminClaims(t, got.AccessToken)
				assertEqual(t, "claims.AdminID", tt.expected.user.ID, claims.AdminID)
				assertEqual(t, "claims.Email", tt.expected.user.Email, claims.Email)
				assertEqual(t, "claims.PrivilegeGroup", tt.privilegeOut.AdminPrivilegeGroup, claims.PrivilegeGroup)
				assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)

				// The old token is consumed and a new one joins its family.
				used := tt.expected.usedToken
				wantTokens[used] = expectUsed(t, startAt, beforeTokens[used], afterTokens[used])
				inserted := insertedRows(beforeTokens, afterTokens)
				assertEqual(t, "inserted refresh tokens", 1, len(inserted))
				assertNewRefreshToken(t, startAt, inserted[0], tt.expected.user.ID, got.RefreshToken)
				assertEqual(t, "new token FamilyID", beforeTokens[used].FamilyID, inserted[0].FamilyID)
				wantTokens[inserted[0].ID] = inserted[0]
			} else {
				assertEqual(t, "AccessToken", "", got.AccessToken)
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
			}
			assertEqual(t, "refresh tokens", wantTokens, afterTokens)
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}

func TestUserAdminService_ChangeAdminPassword(t *testing.T) {
	type input struct {
		UserId      int
		OldPassword string
		NewPassword string
	}
	type expected struct {
		success        bool
		errorCode      int
		privilegeCalls int
		revokedTokens  []uint // IDs of the refresh tokens the call revokes
	}
	type testCase struct {
		name         string
		input        input
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// {{User table}}
	// +---------------+----------+--------------+
	// | Username      | Password | Note         |
	// +---------------+----------+--------------+
	// | ok            | oldPass  |              |
	// | priv-fail     | oldPass  |              |
	// | wrong-old     | oldPass  |              |
	// | deleted-admin | oldPass  | soft deleted |
	// +---------------+----------+--------------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "ok", Role: "Admin", Password: "oldPass"},
		{Username: "priv-fail", Role: "Admin", Password: "oldPass"},
		{Username: "wrong-old", Role: "Admin", Password: "oldPass"},
		{Username: "deleted-admin", Role: "Admin", Password: "oldPass", DeletedAt: new(helpers.TimeNow())},
	})

	// {{RefreshToken table}}
	// +---------------+--------+
	// | User          | Tokens |
	// +---------------+--------+
	// | ok            | 2      |
	// | priv-fail     | 2      |
	// | wrong-old     | 2      |
	// | deleted-admin | 2      |
	// +---------------+--------+
	seedRefreshTokens := f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: seedUsers[0].ID}, {UserID: seedUsers[0].ID},
		{UserID: seedUsers[1].ID}, {UserID: seedUsers[1].ID},
		{UserID: seedUsers[2].ID}, {UserID: seedUsers[2].ID},
		{UserID: seedUsers[3].ID}, {UserID: seedUsers[3].ID},
	})

	defaultPrivilegeOut := func() *permissionSvc.GetAdminGroupPrivilegeOut {
		return &permissionSvc.GetAdminGroupPrivilegeOut{
			BaseOut:             dto.BaseOut{Success: true},
			AdminPrivilegeGroup: "SuperAdmin",
		}
	}

	tests := []testCase{
		{
			name:         "rejects an empty admin id",
			input:        input{UserId: 0, OldPassword: "oldPass", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an empty new password",
			input:        input{UserId: int(seedUsers[0].ID), OldPassword: "oldPass", NewPassword: ""},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an empty old password",
			input:        input{UserId: int(seedUsers[0].ID), OldPassword: "", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a new password shorter than the minimum",
			input:        input{UserId: int(seedUsers[0].ID), OldPassword: "oldPass", NewPassword: "short"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a new password equal to the old one",
			input:        input{UserId: int(seedUsers[0].ID), OldPassword: "oldPass123", NewPassword: "oldPass123"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an unknown admin",
			input:        input{UserId: unknownID, OldPassword: "oldPass", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusNotFound},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a soft deleted admin",
			input:        input{UserId: int(seedUsers[3].ID), OldPassword: "oldPass", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusNotFound},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a wrong old password",
			input:        input{UserId: int(seedUsers[2].ID), OldPassword: "nope", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:     "privilege lookup failure rolls back the password and token changes",
			input:    input{UserId: int(seedUsers[1].ID), OldPassword: "oldPass", NewPassword: "newPass123"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:  "changes the password and rotates refresh tokens",
			input: input{UserId: int(seedUsers[0].ID), OldPassword: "oldPass", NewPassword: "newPass123"},
			expected: expected{
				success:        true,
				privilegeCalls: 1,
				revokedTokens:  []uint{seedRefreshTokens[0].ID, seedRefreshTokens[1].ID},
			},
			privilegeOut: defaultPrivilegeOut(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", tt.input.UserId, in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.AdminService.ChangeAdminPassword(context.Background(), &userSvc.AdminChangePasswordIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: tt.input.UserId,
				OldPassword: tt.input.OldPassword,
				NewPassword: tt.input.NewPassword,
			})
			assertEqual(t, "ChangeAdminPassword() success", tt.expected.success, got.Success)
			assertEqual(t, "ChangeAdminPassword() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)

			// 3. Check everything that might have changed.
			afterUsers := f.UserQuery.GetAllUsers()
			wantUsers := maps.Clone(beforeUsers)
			afterTokens := f.UserQuery.GetAllRefreshTokens()
			wantTokens := maps.Clone(beforeTokens)
			for _, id := range tt.expected.revokedTokens {
				wantTokens[id] = expectRevoked(t, startAt, beforeTokens[id], afterTokens[id])
			}
			if tt.expected.success == true {
				assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)
				claims := parseAdminClaims(t, got.AccessToken)
				assertEqual(t, "claims.AdminID", uint(tt.input.UserId), claims.AdminID)

				// Only the password changes; the stored hash is checked against both passwords.
				id := uint(tt.input.UserId)
				updated := afterUsers[id]
				assertTrue(t, "new password verifies", helpers.VerifyPassword(tt.input.NewPassword, updated.Password))
				assertFalse(t, "old password verifies", helpers.VerifyPassword(tt.input.OldPassword, updated.Password))
				user := beforeUsers[id]
				user.Password = updated.Password
				wantUsers[id] = user

				inserted := insertedRows(beforeTokens, afterTokens)
				assertEqual(t, "inserted refresh tokens", 1, len(inserted))
				assertNewRefreshToken(t, startAt, inserted[0], id, got.RefreshToken)
				wantTokens[inserted[0].ID] = inserted[0]
			} else {
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
			}
			assertEqual(t, "users", wantUsers, afterUsers)
			assertEqual(t, "refresh tokens", wantTokens, afterTokens)
		})
	}
}

func TestUserAdminService_GetActiveAdminSession(t *testing.T) {
	type expected struct {
		success        bool
		errorCode      int
		isActive       bool
		privilegeGroup string
		privilegeGet   int
	}
	type testCase struct {
		name         string
		adminID      int
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// +---------------+-------+-----------+
	// | Username      | Role  | DeletedAt |
	// +---------------+-------+-----------+
	// | active-admin  | Admin | NULL      |
	// | deleted-admin | Admin | NOW       |
	// | plain-user    | User  | NULL      |
	// +---------------+-------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "active-admin", Role: "Admin"},
		{Username: "deleted-admin", Role: "Admin", DeletedAt: new(helpers.TimeNow())},
		{Username: "plain-user", Role: "User"},
	})

	defaultPrivilegeOut := func() *permissionSvc.GetAdminGroupPrivilegeOut {
		return &permissionSvc.GetAdminGroupPrivilegeOut{
			BaseOut:             dto.BaseOut{Success: true},
			AdminPrivilegeGroup: "SuperAdmin",
		}
	}

	tests := []testCase{
		{
			name:         "active admin returns the current privilege group",
			adminID:      int(seedUsers[0].ID),
			expected:     expected{success: true, isActive: true, privilegeGroup: "SuperAdmin", privilegeGet: 1},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:     "admin without a privilege group is not active",
			adminID:  int(seedUsers[0].ID),
			expected: expected{success: true, isActive: false, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.AdminPrivilegeGroup = ""
			}),
		},
		{
			name:     "propagates a failing privilege lookup",
			adminID:  int(seedUsers[0].ID),
			expected: expected{errorCode: http.StatusInternalServerError, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:         "deleted admin is not active",
			adminID:      int(seedUsers[1].ID),
			expected:     expected{success: true, isActive: false},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "non-admin user is not active",
			adminID:      int(seedUsers[2].ID),
			expected:     expected{success: true, isActive: false},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "unknown id is not active",
			adminID:      unknownID,
			expected:     expected{success: true, isActive: false},
			privilegeOut: defaultPrivilegeOut(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", tt.adminID, in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()

			// 2. Run it.
			got := f.AdminService.GetActiveAdminSession(context.Background(), &userSvc.GetActiveAdminSessionIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: tt.adminID,
			})
			assertEqual(t, "GetActiveAdminSession() success", tt.expected.success, got.Success)
			assertEqual(t, "GetActiveAdminSession() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetActiveAdminSession() isActive", tt.expected.isActive, got.IsActive)
			assertEqual(t, "GetActiveAdminSession() privilegeGroup", tt.expected.privilegeGroup, got.PrivilegeGroup)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)

			// 3. Check everything that might have changed.
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}
