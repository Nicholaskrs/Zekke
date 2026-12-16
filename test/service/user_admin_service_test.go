package service_test

import (
	"context"
	"net/http"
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

	// +------------+-----------------+
	// | Username   | Email           |
	// +------------+------------------
	// | taken      | taken@yahoo.com |
	// | other-user | taken@gmail.com |
	// +----------+-------------------+
	f.SeedUsers(t, []fixture.UserRow{
		{Username: "taken", Email: "taken@yahoo.com"},
		{Username: "other-user", Email: "taken@gmail.com"},
	})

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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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
				UserAdminId:         10,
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

			initialUserCount := f.UserQuery.CountUsers()

			startTs := helpers.TimeNow()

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

			count := f.UserQuery.CountUsers()

			if assignCalls != tt.expected.assignCalls {
				t.Fatalf("ChangeAdminPrivilegeRole calls = %d, want %d", assignCalls, tt.expected.assignCalls)
			}
			if hasPrivCalls != tt.expected.privilegeCalls {
				t.Fatalf("HasPrivilege calls = %d, want %d", hasPrivCalls, tt.expected.privilegeCalls)
			}
			if existsCalls != tt.expected.groupExistsCalls {
				t.Fatalf("CheckAdminGroupPrivilegeExists calls = %d, want %d", existsCalls, tt.expected.groupExistsCalls)
			}

			if tt.expected.success == false {
				// User not changed.
				assertEqual(t, "UserCount", initialUserCount, count)
				return
			}

			insertedUser := f.UserQuery.FindByID(got.InsertedUserId)
			assertNil(t, "RegisterNewAdmin check inserted user", insertedUser.DeletedAt)
			assertNotEmpty(t, "RegisterNewAdmin check inserted user", insertedUser.ExternalID)
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.Username, tt.input.Username)
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.Email, tt.input.Email)
			assertTrue(t, "RegisterNewAdmin check inserted user", helpers.VerifyPassword(tt.input.Password, insertedUser.Password))
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.FullName, tt.input.FullName)
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.Role, "Admin")
			assertTimeAfter(t, "RegisterNewAdmin check inserted user", startTs, insertedUser.Timestamp.CreatedTs)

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
	}
	type testCase struct {
		name         string
		input        input
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// +---------------+-------+--------------+
	// | Username      | Role  | DeletedAt    |
	// +---------------+-------+--------------+
	// | root          | Admin | NULL         |
	// | plain-user    | User  | NULL         |
	// | deleted-admin | Admin | NOW		  |
	// +---------------+-------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "root", Email: "root@test.com", Role: "Admin", Password: "secret123"},
		{Username: "plain-user", Role: "User", Password: "secret123"},
		{Username: "deleted-admin", Role: "Admin", Password: "secret123", DeletedAt: new(time.Now())},
	})
	root := users[0]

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
			expected:     expected{success: true, privilegeGet: 1},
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
			expected: expected{errorCode: http.StatusInternalServerError, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:     "propagates a missing privilege group",
			input:    input{Username: "root", Password: "secret123"},
			expected: expected{errorCode: http.StatusNotFound, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusNotFound
			}),
		},
		{
			name:     "rejects an admin without a privilege group",
			input:    input{Username: "root", Password: "secret123"},
			expected: expected{errorCode: http.StatusForbidden, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.AdminPrivilegeGroup = ""
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", int(root.ID), in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			initialTokens := f.UserQuery.CountRefreshTokens()
			startTs := helpers.TimeNow()

			got := f.AdminService.LoginUserAdmin(context.Background(), &userSvc.LoginUserAdminIn{
				Trace:    fixture.TestTrace(),
				Username: tt.input.Username,
				Password: tt.input.Password,
			})
			assertEqual(t, "LoginUserAdmin() success", tt.expected.success, got.Success)
			assertEqual(t, "LoginUserAdmin() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)

			if tt.expected.success == false {
				assertEqual(t, "RefreshTokenCount", initialTokens, f.UserQuery.CountRefreshTokens())
				assertEqual(t, "Token", "", got.Token)
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
				return
			}

			assertEqual(t, "UserID", root.ID, got.UserID)
			assertEqual(t, "AdminGroupPrivilege", "SuperAdmin", got.AdminGroupPrivilege)
			assertEqual(t, "FullName", "Test User", got.FullName)
			assertEqual(t, "Username", "root", got.Username)
			assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)

			claims := parseAdminClaims(t, got.Token)
			assertEqual(t, "claims.AdminID", root.ID, claims.AdminID)
			assertEqual(t, "claims.Email", "root@test.com", claims.Email)
			assertEqual(t, "claims.PrivilegeGroup", "SuperAdmin", claims.PrivilegeGroup)
			assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)

			assertEqual(t, "RefreshTokenCount", initialTokens+1, f.UserQuery.CountRefreshTokens())
			stored := findTokenByRaw(f.UserQuery.FindRefreshTokensByUserID(root.ID), got.RefreshToken)
			if stored == nil {
				t.Fatal("refresh token is not stored (hashed) for the admin")
			}
			assertNotEmpty(t, "stored FamilyID", stored.FamilyID)
			assertNil(t, "stored UsedAt", stored.UsedAt)
			assertNil(t, "stored RevokedAt", stored.RevokedAt)
			assertWithin(t, "stored ExpireAt", startTs.Add(constants.RefreshTTL), *stored.ExpireAt, time.Minute)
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
		userIdx        []int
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

	// +--------------+--------------+
	// | Username     | Note         |
	// +--------------+--------------+
	// | user-1..3    | active       |
	// | deleted-user | soft deleted |
	// +--------------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "user-1"},
		{Username: "user-2"},
		{Username: "user-3"},
		{Username: "deleted-user", DeletedAt: new(time.Now())},
	})

	defaultHasPrivilegeOut := func() *permissionSvc.HasPrivilegeOut {
		return &permissionSvc.HasPrivilegeOut{BaseOut: dto.BaseOut{Success: true}, IsAllowed: true}
	}

	tests := []testCase{
		{
			name:            "returns the first page",
			input:           input{Limit: 2, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userIdx: []int{0, 1}, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "returns the remaining rows on the last page",
			input:           input{Limit: 2, Page: 2, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userIdx: []int{2}, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "returns everything when the limit is large and hides deleted users",
			input:           input{Limit: 100, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userIdx: []int{0, 1, 2}, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "page past the end is empty but keeps the total",
			input:           input{Limit: 2, Page: 5, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userIdx: []int{}, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:     "rejects a caller without the privilege",
			input:    input{Limit: 10, Page: 1, AdminPrivilegeGroup: "Auditor"},
			expected: expected{errorCode: http.StatusForbidden, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.IsAllowed = false
			}),
		},
		{
			name:     "propagates a failing privilege check",
			input:    input{Limit: 10, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1},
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

			initialCount := f.UserQuery.CountUsers()

			got := f.AdminService.FilterUser(context.Background(), &userSvc.AdminFilterUserIn{
				Trace:               fixture.TestTrace(),
				PaginateIn:          dto.PaginateIn{Limit: tt.input.Limit, Page: tt.input.Page},
				AdminUserId:         10,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
			})
			assertEqual(t, "FilterUser() success", tt.expected.success, got.Success)
			assertEqual(t, "FilterUser() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)
			assertEqual(t, "UserCount", initialCount, f.UserQuery.CountUsers())

			if tt.expected.success == false {
				assertEqual(t, "FilterUser() users", 0, len(got.Users))
				assertEqual(t, "FilterUser() total rows", 0, got.TotalRows)
				return
			}
			assertEqual(t, "FilterUser() users", len(tt.expected.userIdx), len(got.Users))
			assertEqual(t, "FilterUser() total rows", tt.expected.totalRows, got.TotalRows)
			for key, idx := range tt.expected.userIdx {
				assertEqual(t, "FilterUser() users data", users[idx], got.Users[key])
			}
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
	// +--------------+--------------+
	// | Username     | DeletedAt    |
	// +--------------+--------------+
	// | target       | NULL         |
	// | bystander    | NULL         |
	// | already-gone | NOW			 |
	// +--------------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "target"},
		{Username: "bystander"},
		{Username: "already-gone", DeletedAt: new(time.Now())},
		{Username: "root-admin"},
	})

	// {{RefreshToken table}}
	// +---------+
	// | UserIdx |
	// +---------+
	// | 0  	 |
	// | 0    	 |
	// | 1 		 |
	// +---------+
	f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: users[0].ID},
		{UserID: users[0].ID},
		{UserID: users[1].ID},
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
			input:           input{UserId: 0, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects a zero admin id",
			input:           input{UserId: int(users[0].ID), AdminUserId: 0, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects empty admin privilege group",
			input:           input{UserId: int(users[0].ID), AdminUserId: 888, AdminPrivilegeGroup: ""},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects a negative user id before checking privilege",
			input:           input{UserId: -1, AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:     "rejects a caller without the privilege",
			input:    input{UserId: int(users[0].ID), AdminUserId: 888, AdminPrivilegeGroup: "Auditor"},
			expected: expected{errorCode: http.StatusForbidden, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.IsAllowed = false
			}),
			groupOut: defaultGroupOut(),
		},
		{
			name:     "propagates a failing privilege check",
			input:    input{UserId: int(users[0].ID), AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
			groupOut: defaultGroupOut(),
		},
		{
			name:            "unknown user",
			input:           input{UserId: 999999, AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "already deleted user",
			input:           input{UserId: int(users[2].ID), AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects deleting your own account",
			input:           input{UserId: int(users[1].ID), AdminUserId: int(users[1].ID), AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "rejects deleting a SuperUser administrator",
			input:           input{UserId: int(users[3].ID), AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusForbidden, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut: fixture.Modify(defaultGroupOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.AdminPrivilegeGroup = constants.SuperUserPrivilegeGroup
			}),
		},
		{
			name:            "propagates a failing privilege group lookup",
			input:           input{UserId: int(users[1].ID), AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut: fixture.Modify(defaultGroupOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:            "soft deletes the user and revokes its refresh tokens",
			input:           input{UserId: int(users[0].ID), AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, privilegeCalls: 1, groupGet: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
			groupOut:        defaultGroupOut(),
		},
		{
			name:            "deleting the same user again is not found",
			input:           input{UserId: int(users[0].ID), AdminUserId: 888, AdminPrivilegeGroup: "SuperAdmin"},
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

			initialCount := f.UserQuery.CountUsers()
			initialActiveUserCount := f.UserQuery.CountActiveUsers()
			startAt := time.Now()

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

			// Soft delete: rows are never removed.
			assertEqual(t, "UserCount", initialCount, f.UserQuery.CountUsers())

			if tt.expected.success == false {
				assertEqual(t, "ActiveUserCount", initialActiveUserCount, f.UserQuery.CountActiveUsers())
				return
			}
			deletedUser := f.UserQuery.FindByID(uint(tt.input.UserId))

			assertTimeAfter(t, "DeletedAt", startAt.Add(-time.Second), *deletedUser.DeletedAt)
			assertEqual(t, "ActiveUserCount", initialActiveUserCount-1, f.UserQuery.CountActiveUsers())
			targetTokensAfter := f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))
			for _, tk := range targetTokensAfter {
				assertTrue(t, "target token revoked", tk.RevokedAt != nil)
			}
		})
	}
}

func TestUserAdminService_Refresh(t *testing.T) {
	type input struct {
		UserId       int
		RefreshToken string
	}
	type expected struct {
		success       bool
		errorCode     int
		revokedFamily string // family expected to be fully revoked
		privilegeGet  int
	}
	type testCase struct {
		name         string
		input        input
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	now := helpers.TimeNow()

	// +---------------+------------------+--------+-----------+
	// | Username      | Email            | Role   | DeletedAt |
	// +---------------+------------------+--------+-----------+
	// | admin-a       | admin-a@test.com | Admin  | NULL      |
	// | admin-b	   | {randomized}     | Admin  | NULL      |
	// | deleted-admin | {randomized}     | Admin  | NOW	   |
	// +---------------+------------------+--------+-----------+
	users := f.SeedUsers(t, []fixture.UserRow{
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
	// +---------------+----------------+--------+---------+
	// | Token         | User           | Family | State   |
	// +---------------+----------------+--------+---------+
	// | valid         | admin-a     	| fam-ok | valid   |
	// | expired       | admin-a     	| fam-ex | expired |
	// | revoked       | admin-a     	| fam-rv | revoked |
	// | used          | admin-a     	| fam-us | used    |
	// | b-token       | admin-b     	| fam-b  | valid   |
	// | deleted-token | deleted-admin  | fam-dl | valid   |
	// +---------------+-------+--------+---------+
	f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: users[0].ID, Token: "valid", Family: "fam-ok"},
		{UserID: users[0].ID, Token: "expired", Family: "fam-ex", ExpireAt: now.Add(-time.Hour)},
		{UserID: users[0].ID, Token: "revoked", Family: "fam-rv", RevokedAt: new(now)},
		{UserID: users[0].ID, Token: "used", Family: "fam-us", UsedAt: new(now)},
		{UserID: users[1].ID, Token: "b-token", Family: "fam-b"},
		{UserID: users[2].ID, Token: "deleted-token", Family: "fam-dl"},
		{UserID: users[3].ID, Token: "user-token", Family: "fam-us2"},
	})

	// Cases are sequential: the replay case depends on the success case before it.
	tests := []testCase{
		{
			name:         "rotates a valid refresh token",
			input:        input{UserId: int(users[0].ID), RefreshToken: "valid"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{success: true, privilegeGet: 1},
		},
		{
			name:         "replaying a consumed token revokes its whole family",
			input:        input{UserId: int(users[0].ID), RefreshToken: "valid"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden, revokedFamily: "fam-ok"},
		},
		{
			name:         "reusing a used token revokes its family",
			input:        input{UserId: int(users[0].ID), RefreshToken: "used"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden, revokedFamily: "fam-us"},
		},
		{
			name:         "rejects an expired token",
			input:        input{UserId: int(users[0].ID), RefreshToken: "expired"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden},
		},
		{
			name:         "rejects a revoked token",
			input:        input{UserId: int(users[0].ID), RefreshToken: "revoked"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusForbidden},
		},
		{
			name:         "rejects an unknown token",
			input:        input{UserId: int(users[0].ID), RefreshToken: "ghost"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects an empty token",
			input:        input{UserId: int(users[0].ID), RefreshToken: ""},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects a normal user's refresh token",
			input:        input{UserId: int(users[3].ID), RefreshToken: "user-token"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "propagates a failing privilege lookup without consuming the token",
			input:    input{UserId: int(users[1].ID), RefreshToken: "b-token"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:         "rejects a token whose owner is soft deleted",
			input:        input{UserId: int(users[2].ID), RefreshToken: "deleted-token"},
			privilegeOut: defaultPrivilegeOut(),
			expected:     expected{errorCode: http.StatusNotFound},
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

			initialCount := f.UserQuery.CountRefreshTokens()
			before := f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))
			startTs := helpers.TimeNow()

			got := f.AdminService.Refresh(context.Background(), &userSvc.AdminRefreshIn{
				Trace:        fixture.TestTrace(),
				RefreshToken: tt.input.RefreshToken,
			})
			assertEqual(t, "Refresh() success", tt.expected.success, got.Success)
			assertEqual(t, "Refresh() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)

			after := f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))

			if tt.expected.success == false {
				assertEqual(t, "RefreshTokenCount", initialCount, f.UserQuery.CountRefreshTokens())
				assertEqual(t, "AccessToken", "", got.AccessToken)
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
				if tt.expected.revokedFamily != "" {
					found := false
					for _, tk := range after {
						if tk.FamilyID == tt.expected.revokedFamily {
							found = true
							assertTrue(t, "family token revoked", tk.RevokedAt != nil)
						}
					}
					assertTrue(t, "family has tokens", found)
					return
				}
				for i := range before {
					assertEqual(t, "UsedAt unchanged", before[i].UsedAt == nil, after[i].UsedAt == nil)
					assertEqual(t, "RevokedAt unchanged", before[i].RevokedAt == nil, after[i].RevokedAt == nil)
				}
				return
			}

			assertEqual(t, "RefreshTokenCount", initialCount+1, f.UserQuery.CountRefreshTokens())
			assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)

			claims := parseAdminClaims(t, got.AccessToken)
			assertEqual(t, "claims.AdminID", uint(tt.input.UserId), claims.AdminID)
			assertEqual(t, "claims.Email", "admin-a@test.com", claims.Email)
			assertEqual(t, "claims.PrivilegeGroup", "SuperAdmin", claims.PrivilegeGroup)
			assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)

			old := findTokenByRaw(after, tt.input.RefreshToken)
			assertTrue(t, "old token is consumed", old != nil && old.UsedAt != nil)
			assertNil(t, "old token RevokedAt", old.RevokedAt)

			rotated := findTokenByRaw(after, got.RefreshToken)
			if rotated == nil {
				t.Fatal("rotated refresh token is not stored")
			}
			assertTrue(t, "new token differs", got.RefreshToken != tt.input.RefreshToken)
			assertEqual(t, "rotated FamilyID", old.FamilyID, rotated.FamilyID)
			assertNil(t, "rotated UsedAt", rotated.UsedAt)
			assertNil(t, "rotated RevokedAt", rotated.RevokedAt)
			assertWithin(t, "rotated ExpireAt", startTs.Add(constants.RefreshTTL), *rotated.ExpireAt, time.Minute)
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
		validUserId    bool
	}
	type testCase struct {
		name         string
		input        input
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// {{User table}}
	// +---------------+-----------+--------------+
	// | Username      | Password  | Note         |
	// +---------------+-----------+--------------+
	// | ok            | oldPass   |              |
	// | priv-fail     | oldPass   |              |
	// | wrong-old     | oldPass   |              |
	// | deleted-admin | oldPass   | soft deleted |
	// +---------------+-----------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "ok", Role: "Admin", Password: "oldPass"},
		{Username: "priv-fail", Role: "Admin", Password: "oldPass"},
		{Username: "wrong-old", Role: "Admin", Password: "oldPass"},
		{Username: "deleted-admin", Role: "Admin", Password: "oldPass", DeletedAt: new(time.Now())},
	})

	// {{RefreshToken table}}
	for _, u := range users {
		f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{{UserID: u.ID}, {UserID: u.ID}})
	}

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
			input:        input{UserId: int(users[0].ID), OldPassword: "oldPass", NewPassword: ""},
			expected:     expected{errorCode: http.StatusBadRequest, validUserId: true},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an empty old password",
			input:        input{UserId: int(users[0].ID), OldPassword: "", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusBadRequest, validUserId: true},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a new password shorter than the minimum",
			input:        input{UserId: int(users[0].ID), OldPassword: "oldPass", NewPassword: "short"},
			expected:     expected{errorCode: http.StatusBadRequest, validUserId: true},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a new password equal to the old one",
			input:        input{UserId: int(users[0].ID), OldPassword: "oldPass123", NewPassword: "oldPass123"},
			expected:     expected{errorCode: http.StatusBadRequest, validUserId: true},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an unknown admin",
			input:        input{UserId: 999999, OldPassword: "oldPass", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusNotFound},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a soft deleted admin",
			input:        input{UserId: int(users[3].ID), OldPassword: "oldPass", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusNotFound, validUserId: true},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a wrong old password",
			input:        input{UserId: int(users[2].ID), OldPassword: "nope", NewPassword: "newPass123"},
			expected:     expected{errorCode: http.StatusBadRequest, validUserId: true},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:     "privilege lookup failure rolls back the password and token changes",
			input:    input{UserId: int(users[1].ID), OldPassword: "oldPass", NewPassword: "newPass123"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1, validUserId: true},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:         "changes the password and rotates refresh tokens",
			input:        input{UserId: int(users[0].ID), OldPassword: "oldPass", NewPassword: "newPass123"},
			expected:     expected{success: true, privilegeCalls: 1, validUserId: true},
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

			initialTokens := f.UserQuery.CountRefreshTokens()
			var passwordBefore string
			var tokensBefore []model.RefreshToken
			if tt.expected.validUserId == true {
				passwordBefore = f.UserQuery.FindByID(uint(tt.input.UserId)).Password
				tokensBefore = f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))
			}
			startTs := helpers.TimeNow()

			got := f.AdminService.ChangeAdminPassword(context.Background(), &userSvc.AdminChangePasswordIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: tt.input.UserId,
				OldPassword: tt.input.OldPassword,
				NewPassword: tt.input.NewPassword,
			})
			assertEqual(t, "ChangeAdminPassword() success", tt.expected.success, got.Success)
			assertEqual(t, "ChangeAdminPassword() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)

			if tt.expected.success == false {
				assertEqual(t, "RefreshTokenCount", initialTokens, f.UserQuery.CountRefreshTokens())
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
				if tt.expected.validUserId == false {
					return
				}
				assertEqual(t, "password unchanged", passwordBefore, f.UserQuery.FindByID(uint(tt.input.UserId)).Password)
				tokensAfter := f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))
				assertEqual(t, "token count", len(tokensBefore), len(tokensAfter))
				for i := range tokensBefore {
					assertEqual(t, "RevokedAt unchanged", tokensBefore[i].RevokedAt == nil, tokensAfter[i].RevokedAt == nil)
				}
				return
			}

			assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)
			assertNotEmpty(t, "RefreshToken", got.RefreshToken)
			claims := parseAdminClaims(t, got.AccessToken)
			assertEqual(t, "claims.AdminID", uint(tt.input.UserId), claims.AdminID)

			updated := f.UserQuery.FindByID(uint(tt.input.UserId))
			assertTrue(t, "new password verifies", helpers.VerifyPassword(tt.input.NewPassword, updated.Password))
			assertTrue(t, "old password no longer verifies", !helpers.VerifyPassword(tt.input.OldPassword, updated.Password))

			assertEqual(t, "RefreshTokenCount", initialTokens+1, f.UserQuery.CountRefreshTokens())
			tokensAfter := f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))
			newToken := findTokenByRaw(tokensAfter, got.RefreshToken)
			if newToken == nil {
				t.Fatal("new refresh token is not stored")
			}
			assertNil(t, "new token RevokedAt", newToken.RevokedAt)
			assertNil(t, "new token UsedAt", newToken.UsedAt)
			assertWithin(t, "new token ExpireAt", startTs.Add(constants.RefreshTTL), *newToken.ExpireAt, time.Minute)
			for _, tk := range tokensAfter {
				if tk.ID != newToken.ID {
					assertTrue(t, "previous token revoked", tk.RevokedAt != nil)
				}
			}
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
		adminID      func(users []*model.User) int
		expected     expected
		privilegeOut *permissionSvc.GetAdminGroupPrivilegeOut
	}

	f := fixture.NewUserFixture(t)
	now := helpers.TimeNow()

	// +---------------+--------+-----------+
	// | Username      | Role   | DeletedAt |
	// +---------------+--------+-----------+
	// | active-admin  | Admin  | NULL      |
	// | deleted-admin | Admin  | NOW       |
	// | plain-user    | User   | NULL      |
	// +---------------+--------+-----------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "active-admin", Role: "Admin"},
		{Username: "deleted-admin", Role: "Admin", DeletedAt: new(now)},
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
			adminID:      func(u []*model.User) int { return int(u[0].ID) },
			expected:     expected{success: true, isActive: true, privilegeGroup: "SuperAdmin", privilegeGet: 1},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:     "admin without a privilege group is not active",
			adminID:  func(u []*model.User) int { return int(u[0].ID) },
			expected: expected{success: true, isActive: false, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.AdminPrivilegeGroup = ""
			}),
		},
		{
			name:     "propagates a failing privilege lookup",
			adminID:  func(u []*model.User) int { return int(u[0].ID) },
			expected: expected{errorCode: http.StatusInternalServerError, privilegeGet: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:         "deleted admin is not active",
			adminID:      func(u []*model.User) int { return int(u[1].ID) },
			expected:     expected{success: true, isActive: false},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "non-admin user is not active",
			adminID:      func(u []*model.User) int { return int(u[2].ID) },
			expected:     expected{success: true, isActive: false},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "unknown id is not active",
			adminID:      func([]*model.User) int { return 999999 },
			expected:     expected{success: true, isActive: false},
			privilegeOut: defaultPrivilegeOut(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adminID := tt.adminID(users)
			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", adminID, in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			got := f.AdminService.GetActiveAdminSession(context.Background(), &userSvc.GetActiveAdminSessionIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: adminID,
			})
			assertEqual(t, "GetActiveAdminSession() success", tt.expected.success, got.Success)
			assertEqual(t, "GetActiveAdminSession() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetActiveAdminSession() isActive", tt.expected.isActive, got.IsActive)
			assertEqual(t, "GetActiveAdminSession() privilegeGroup", tt.expected.privilegeGroup, got.PrivilegeGroup)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)
		})
	}
}
