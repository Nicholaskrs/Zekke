package service_test

import (
	"context"
	"net/http"
	dto "template-go/base/base"
	"template-go/base/constants"
	"template-go/base/helpers"
	"template-go/data/model"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/modules/user/permission"
	userSvc "template-go/modules/user/svc"
	"template-go/test/fixture"
	"testing"
	"time"

	"github.com/golang-jwt/jwt"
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
				assertEqual(t, "PermissionMockInput", in.AdminPrivilegeGroup, tt.input.PrivilegeGroup)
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

			startTs, err := helpers.TimeNow()
			if err != nil {
				t.Fatal(err)
			}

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
			AssertNil(t, "RegisterNewAdmin check inserted user", insertedUser.DeletedAt)
			assertNotEmpty(t, "RegisterNewAdmin check inserted user", insertedUser.ExternalID)
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.Username, tt.input.Username)
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.Email, tt.input.Email)
			AssertTrue(t, "RegisterNewAdmin check inserted user", helpers.VerifyPassword(tt.input.Password, insertedUser.Password))
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.FullName, tt.input.FullName)
			assertEqual(t, "RegisterNewAdmin check inserted user", insertedUser.Role, "Admin")
			assertTimeAfter(t, "RegisterNewAdmin check inserted user", startTs, insertedUser.Timestamp.CreatedTs)

		})
	}
}

// parseAdminClaims verifies the signature of an access token issued by UserAdminService.
func parseAdminClaims(t *testing.T, token string) *userSvc.AdminAuthCustomClaims {
	t.Helper()
	claims := &userSvc.AdminAuthCustomClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(testJwtSecret), nil
	})
	if err != nil || !parsed.Valid {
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
	// | Username      | Role  | Note         |
	// +---------------+-------+--------------+
	// | root          | Admin | active       |
	// | plain-user    | User  | not an admin |
	// | deleted-admin | Admin | soft deleted |
	// +---------------+-------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "root", Email: "root@test.com", Role: "Admin", Password: "secret123"},
		{Username: "plain-user", Role: "User", Password: "secret123"},
		{Username: "deleted-admin", Role: "Admin", Password: "secret123", DeletedAt: ptr(time.Now())},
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
			startTs, err := helpers.TimeNow()
			if err != nil {
				t.Fatal(err)
			}

			got := f.AdminService.LoginUserAdmin(context.Background(), &userSvc.LoginUserAdminIn{
				Trace:    fixture.TestTrace(),
				Username: tt.input.Username,
				Password: tt.input.Password,
			})
			assertEqual(t, "LoginUserAdmin() success", tt.expected.success, got.Success)
			assertEqual(t, "LoginUserAdmin() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeGet, privilegeCalls)

			if !tt.expected.success {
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
			AssertNil(t, "stored UsedAt", stored.UsedAt)
			AssertNil(t, "stored RevokedAt", stored.RevokedAt)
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
		userCount      int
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
	f.SeedUsers(t, []fixture.UserRow{
		{Username: "user-1"},
		{Username: "user-2"},
		{Username: "user-3"},
		{Username: "deleted-user", DeletedAt: ptr(time.Now())},
	})

	defaultHasPrivilegeOut := func() *permissionSvc.HasPrivilegeOut {
		return &permissionSvc.HasPrivilegeOut{BaseOut: dto.BaseOut{Success: true}, IsAllowed: true}
	}

	tests := []testCase{
		{
			name:            "returns the first page",
			input:           input{Limit: 2, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userCount: 2, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "returns the remaining rows on the last page",
			input:           input{Limit: 2, Page: 2, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userCount: 1, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "returns everything when the limit is large and hides deleted users",
			input:           input{Limit: 100, Page: 1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userCount: 3, totalRows: 3, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "page past the end is empty but keeps the total",
			input:           input{Limit: 2, Page: 5, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, userCount: 0, totalRows: 3, privilegeCalls: 1},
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

			if !tt.expected.success {
				assertEqual(t, "FilterUser() users", 0, len(got.Users))
				assertEqual(t, "FilterUser() total rows", 0, got.TotalRows)
				return
			}
			assertEqual(t, "FilterUser() users", tt.expected.userCount, len(got.Users))
			assertEqual(t, "FilterUser() total rows", tt.expected.totalRows, got.TotalRows)
			for _, u := range got.Users {
				AssertNil(t, "returned user DeletedAt", u.DeletedAt)
			}
		})
	}
}

func TestUserAdminService_DeleteUser(t *testing.T) {
	type input struct {
		UserKey             string // key into the seeded users; empty uses RawUserId
		RawUserId           int
		AdminPrivilegeGroup string
	}
	type expected struct {
		success        bool
		errorCode      int
		privilegeCalls int
		deleted        bool
	}
	type testCase struct {
		name            string
		input           input
		expected        expected
		hasPrivilegeOut *permissionSvc.HasPrivilegeOut
	}

	f := fixture.NewUserFixture(t)

	// {{User table}}
	// +--------------+--------------+
	// | Username     | Note         |
	// +--------------+--------------+
	// | target       | active       |
	// | bystander    | active       |
	// | already-gone | soft deleted |
	// +--------------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "target"},
		{Username: "bystander"},
		{Username: "already-gone", DeletedAt: ptr(time.Now())},
	})
	userByKey := map[string]*model.User{"target": users[0], "bystander": users[1], "already-gone": users[2]}

	// {{RefreshToken table}}
	f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: users[0].ID},
		{UserID: users[0].ID},
		{UserID: users[1].ID},
	})

	defaultHasPrivilegeOut := func() *permissionSvc.HasPrivilegeOut {
		return &permissionSvc.HasPrivilegeOut{BaseOut: dto.BaseOut{Success: true}, IsAllowed: true}
	}

	// Cases are sequential: "target" is only deleted by the success case.
	tests := []testCase{
		{
			name:            "rejects a zero user id before checking privilege",
			input:           input{RawUserId: 0, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "rejects a negative user id before checking privilege",
			input:           input{RawUserId: -1, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusBadRequest},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:     "rejects a caller without the privilege",
			input:    input{UserKey: "target", AdminPrivilegeGroup: "Auditor"},
			expected: expected{errorCode: http.StatusForbidden, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.IsAllowed = false
			}),
		},
		{
			name:     "propagates a failing privilege check",
			input:    input{UserKey: "target", AdminPrivilegeGroup: "SuperAdmin"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1},
			hasPrivilegeOut: fixture.Modify(defaultHasPrivilegeOut, func(out *permissionSvc.HasPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:            "unknown user",
			input:           input{RawUserId: 999999, AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "already deleted user",
			input:           input{UserKey: "already-gone", AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "soft deletes the user and revokes its refresh tokens",
			input:           input{UserKey: "target", AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{success: true, privilegeCalls: 1, deleted: true},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
		},
		{
			name:            "deleting the same user again is not found",
			input:           input{UserKey: "target", AdminPrivilegeGroup: "SuperAdmin"},
			expected:        expected{errorCode: http.StatusNotFound, privilegeCalls: 1},
			hasPrivilegeOut: defaultHasPrivilegeOut(),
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

			userId := tt.input.RawUserId
			if tt.input.UserKey != "" {
				userId = int(userByKey[tt.input.UserKey].ID)
			}
			initialCount := f.UserQuery.CountUsers()
			targetBefore := f.UserQuery.FindByID(users[0].ID)
			targetTokensBefore := f.UserQuery.FindRefreshTokensByUserID(users[0].ID)

			got := f.AdminService.DeleteUser(context.Background(), &userSvc.AdminDeleteUserIn{
				Trace:               fixture.TestTrace(),
				AdminUserId:         10,
				AdminPrivilegeGroup: tt.input.AdminPrivilegeGroup,
				UserId:              userId,
			})
			assertEqual(t, "DeleteUser() success", tt.expected.success, got.Success)
			assertEqual(t, "DeleteUser() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)

			// Soft delete: rows are never removed.
			assertEqual(t, "UserCount", initialCount, f.UserQuery.CountUsers())

			// The bystander is never affected.
			AssertNil(t, "bystander DeletedAt", f.UserQuery.FindByID(users[1].ID).DeletedAt)
			for _, tk := range f.UserQuery.FindRefreshTokensByUserID(users[1].ID) {
				AssertNil(t, "bystander token RevokedAt", tk.RevokedAt)
			}

			targetAfter := f.UserQuery.FindByID(users[0].ID)
			targetTokensAfter := f.UserQuery.FindRefreshTokensByUserID(users[0].ID)
			if !tt.expected.deleted {
				assertEqual(t, "target DeletedAt unchanged", targetBefore.DeletedAt == nil, targetAfter.DeletedAt == nil)
				for i := range targetTokensBefore {
					assertEqual(t, "target token RevokedAt unchanged", targetTokensBefore[i].RevokedAt == nil, targetTokensAfter[i].RevokedAt == nil)
				}
				return
			}

			AssertTrue(t, "target is soft deleted", targetAfter.DeletedAt != nil)
			assertEqual(t, "target token count", 2, len(targetTokensAfter))
			for _, tk := range targetTokensAfter {
				AssertTrue(t, "target token revoked", tk.RevokedAt != nil)
			}
		})
	}
}

func TestUserAdminService_Refresh(t *testing.T) {
	type input struct {
		UserKey      string
		RefreshToken string
	}
	type expected struct {
		success       bool
		errorCode     int
		revokedFamily string // family expected to be fully revoked
	}
	type testCase struct {
		name     string
		input    input
		expected expected
	}

	f := fixture.NewUserFixture(t)

	now, err := helpers.TimeNow()
	if err != nil {
		t.Fatal(err)
	}

	// {{User table}}
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "admin-a", Email: "admin-a@test.com", Role: "Admin"},
		{Username: "admin-b", Role: "Admin"},
		{Username: "deleted-admin", Role: "Admin", DeletedAt: ptr(now)},
	})
	adminA, adminB, deleted := users[0], users[1], users[2]
	userByKey := map[string]*model.User{"a": adminA, "b": adminB, "deleted": deleted}

	// {{UserPrivilegeGroup table}}
	f.SeedAdminPrivilegeGroup(t, adminA.ID, "SuperAdmin")
	f.SeedAdminPrivilegeGroup(t, deleted.ID, "SuperAdmin")

	// {{RefreshToken table}}
	// +---------------+-------+--------+---------+
	// | Token         | User  | Family | State   |
	// +---------------+-------+--------+---------+
	// | valid         | a     | fam-ok | valid   |
	// | expired       | a     | fam-ex | expired |
	// | revoked       | a     | fam-rv | revoked |
	// | used          | a     | fam-us | used    |
	// | b-token       | b     | fam-b  | valid   |
	// | deleted-token | del.  | fam-dl | valid   |
	// +---------------+-------+--------+---------+
	f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: adminA.ID, Token: "valid", Family: "fam-ok"},
		{UserID: adminA.ID, Token: "expired", Family: "fam-ex", ExpireAt: now.Add(-time.Hour)},
		{UserID: adminA.ID, Token: "revoked", Family: "fam-rv", RevokedAt: ptr(now)},
		{UserID: adminA.ID, Token: "used", Family: "fam-us", UsedAt: ptr(now)},
		{UserID: adminB.ID, Token: "b-token", Family: "fam-b"},
		{UserID: deleted.ID, Token: "deleted-token", Family: "fam-dl"},
	})

	// Cases are sequential: the replay case depends on the success case before it.
	tests := []testCase{
		{
			name:     "rotates a valid refresh token",
			input:    input{UserKey: "a", RefreshToken: "valid"},
			expected: expected{success: true},
		},
		{
			name:     "replaying a consumed token revokes its whole family",
			input:    input{UserKey: "a", RefreshToken: "valid"},
			expected: expected{errorCode: http.StatusForbidden, revokedFamily: "fam-ok"},
		},
		{
			name:     "reusing a used token revokes its family",
			input:    input{UserKey: "a", RefreshToken: "used"},
			expected: expected{errorCode: http.StatusForbidden, revokedFamily: "fam-us"},
		},
		{
			name:     "rejects an expired token",
			input:    input{UserKey: "a", RefreshToken: "expired"},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "rejects a revoked token",
			input:    input{UserKey: "a", RefreshToken: "revoked"},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "rejects an unknown token",
			input:    input{UserKey: "a", RefreshToken: "ghost"},
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "rejects an empty token",
			input:    input{UserKey: "a", RefreshToken: ""},
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "rejects a token owned by another admin",
			input:    input{UserKey: "a", RefreshToken: "b-token"},
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "soft deleted owner rolls the rotation back",
			input:    input{UserKey: "deleted", RefreshToken: "deleted-token"},
			expected: expected{errorCode: http.StatusInternalServerError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := userByKey[tt.input.UserKey]
			initialCount := f.UserQuery.CountRefreshTokens()
			before := f.UserQuery.FindRefreshTokensByUserID(user.ID)
			startTs, err := helpers.TimeNow()
			if err != nil {
				t.Fatal(err)
			}

			got := f.AdminService.Refresh(context.Background(), &userSvc.AdminRefreshIn{
				Trace:        fixture.TestTrace(),
				AdminUserId:  int(user.ID),
				RefreshToken: tt.input.RefreshToken,
			})
			assertEqual(t, "Refresh() success", tt.expected.success, got.Success)
			assertEqual(t, "Refresh() error code", tt.expected.errorCode, got.ErrorCode)

			after := f.UserQuery.FindRefreshTokensByUserID(user.ID)

			if !tt.expected.success {
				assertEqual(t, "RefreshTokenCount", initialCount, f.UserQuery.CountRefreshTokens())
				assertEqual(t, "AccessToken", "", got.AccessToken)
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
				if tt.expected.revokedFamily != "" {
					found := false
					for _, tk := range after {
						if tk.FamilyID == tt.expected.revokedFamily {
							found = true
							AssertTrue(t, "family token revoked", tk.RevokedAt != nil)
						}
					}
					AssertTrue(t, "family has tokens", found)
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
			assertEqual(t, "claims.AdminID", user.ID, claims.AdminID)
			assertEqual(t, "claims.Email", "admin-a@test.com", claims.Email)
			assertEqual(t, "claims.PrivilegeGroup", "SuperAdmin", claims.PrivilegeGroup)
			assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)

			old := findTokenByRaw(after, tt.input.RefreshToken)
			AssertTrue(t, "old token is consumed", old != nil && old.UsedAt != nil)
			AssertNil(t, "old token RevokedAt", old.RevokedAt)

			rotated := findTokenByRaw(after, got.RefreshToken)
			if rotated == nil {
				t.Fatal("rotated refresh token is not stored")
			}
			AssertTrue(t, "new token differs", got.RefreshToken != tt.input.RefreshToken)
			assertEqual(t, "rotated FamilyID", old.FamilyID, rotated.FamilyID)
			AssertNil(t, "rotated UsedAt", rotated.UsedAt)
			AssertNil(t, "rotated RevokedAt", rotated.RevokedAt)
			assertWithin(t, "rotated ExpireAt", startTs.Add(constants.RefreshTTL), *rotated.ExpireAt, time.Minute)
		})
	}
}

func TestUserAdminService_ChangeAdminPassword(t *testing.T) {
	type input struct {
		UserKey     string // key into the seeded users; empty uses RawUserId
		RawUserId   int
		OldPassword string
		NewPassword string
	}
	type expected struct {
		success        bool
		errorCode      int
		privilegeCalls int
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
		{Username: "deleted-admin", Role: "Admin", Password: "oldPass", DeletedAt: ptr(time.Now())},
	})
	userByKey := map[string]*model.User{"ok": users[0], "priv-fail": users[1], "wrong-old": users[2], "deleted": users[3]}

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
			input:        input{RawUserId: 0, OldPassword: "oldPass", NewPassword: "newPass"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an empty new password",
			input:        input{UserKey: "ok", OldPassword: "oldPass", NewPassword: ""},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an empty old password",
			input:        input{UserKey: "ok", OldPassword: "", NewPassword: "newPass"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects an unknown admin",
			input:        input{RawUserId: 999999, OldPassword: "oldPass", NewPassword: "newPass"},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a soft deleted admin",
			input:        input{UserKey: "deleted", OldPassword: "oldPass", NewPassword: "newPass"},
			expected:     expected{errorCode: http.StatusUnauthorized},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:         "rejects a wrong old password",
			input:        input{UserKey: "wrong-old", OldPassword: "nope", NewPassword: "newPass"},
			expected:     expected{errorCode: http.StatusBadRequest},
			privilegeOut: defaultPrivilegeOut(),
		},
		{
			name:     "privilege lookup failure rolls back the password and token changes",
			input:    input{UserKey: "priv-fail", OldPassword: "oldPass", NewPassword: "newPass"},
			expected: expected{errorCode: http.StatusInternalServerError, privilegeCalls: 1},
			privilegeOut: fixture.Modify(defaultPrivilegeOut, func(out *permissionSvc.GetAdminGroupPrivilegeOut) {
				out.Success = false
				out.ErrorCode = http.StatusInternalServerError
			}),
		},
		{
			name:         "changes the password and rotates refresh tokens",
			input:        input{UserKey: "ok", OldPassword: "oldPass", NewPassword: "newPass"},
			expected:     expected{success: true, privilegeCalls: 1},
			privilegeOut: defaultPrivilegeOut(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userId := tt.input.RawUserId
			if tt.input.UserKey != "" {
				userId = int(userByKey[tt.input.UserKey].ID)
			}

			var privilegeCalls int
			f.PermissionService.GetAdminGroupPrivilegeFunc = func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
				assertEqual(t, "GetAdminGroupPrivilegeMockInput", userId, in.UserAdminId)
				privilegeCalls++
				return tt.privilegeOut
			}

			initialTokens := f.UserQuery.CountRefreshTokens()
			var passwordBefore string
			var tokensBefore []model.RefreshToken
			if tt.input.UserKey != "" {
				passwordBefore = f.UserQuery.FindByID(uint(userId)).Password
				tokensBefore = f.UserQuery.FindRefreshTokensByUserID(uint(userId))
			}
			startTs, err := helpers.TimeNow()
			if err != nil {
				t.Fatal(err)
			}

			got := f.AdminService.ChangeAdminPassword(context.Background(), &userSvc.AdminChangePasswordIn{
				Trace:       fixture.TestTrace(),
				UserAdminId: userId,
				OldPassword: tt.input.OldPassword,
				NewPassword: tt.input.NewPassword,
			})
			assertEqual(t, "ChangeAdminPassword() success", tt.expected.success, got.Success)
			assertEqual(t, "ChangeAdminPassword() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "GetAdminGroupPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)

			if !tt.expected.success {
				assertEqual(t, "RefreshTokenCount", initialTokens, f.UserQuery.CountRefreshTokens())
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
				if tt.input.UserKey == "" {
					return
				}
				assertEqual(t, "password unchanged", passwordBefore, f.UserQuery.FindByID(uint(userId)).Password)
				tokensAfter := f.UserQuery.FindRefreshTokensByUserID(uint(userId))
				assertEqual(t, "token count", len(tokensBefore), len(tokensAfter))
				for i := range tokensBefore {
					assertEqual(t, "RevokedAt unchanged", tokensBefore[i].RevokedAt == nil, tokensAfter[i].RevokedAt == nil)
				}
				return
			}

			assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)
			assertNotEmpty(t, "RefreshToken", got.RefreshToken)

			updated := f.UserQuery.FindByID(uint(userId))
			AssertTrue(t, "new password verifies", helpers.VerifyPassword(tt.input.NewPassword, updated.Password))
			AssertTrue(t, "old password no longer verifies", !helpers.VerifyPassword(tt.input.OldPassword, updated.Password))

			assertEqual(t, "RefreshTokenCount", initialTokens+1, f.UserQuery.CountRefreshTokens())
			tokensAfter := f.UserQuery.FindRefreshTokensByUserID(uint(userId))
			newToken := findTokenByRaw(tokensAfter, got.RefreshToken)
			if newToken == nil {
				t.Fatal("new refresh token is not stored")
			}
			AssertNil(t, "new token RevokedAt", newToken.RevokedAt)
			AssertNil(t, "new token UsedAt", newToken.UsedAt)
			assertWithin(t, "new token ExpireAt", startTs.Add(constants.RefreshTTL), *newToken.ExpireAt, time.Minute)
			for _, tk := range tokensAfter {
				if tk.ID != newToken.ID {
					AssertTrue(t, "previous token revoked", tk.RevokedAt != nil)
				}
			}
		})
	}
}
