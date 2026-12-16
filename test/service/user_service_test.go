package service_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/base/helpers"
	"template-go/data/model"
	userSvc "template-go/modules/user/svc"
	"template-go/test/fixture"
	"testing"
	"time"
)

const (
	testJwtSecret = "service-test-secret"
	testJwtIssuer = "zekke-service-test"
)

// parseUserClaims verifies the signature of an access token issued by UserService.
func parseUserClaims(t *testing.T, token string) *auth.UserClaims {
	t.Helper()
	claims, err := auth.ParseUser(token, testJwtSecret, testJwtIssuer)
	if err != nil {
		t.Fatalf("access token is invalid: %v", err)
	}
	return claims
}

// findTokenByRaw returns the stored refresh token whose hash matches the raw token.
func findTokenByRaw(tokens []model.RefreshToken, raw string) *model.RefreshToken {
	hash := helpers.HashToken(raw)
	for i := range tokens {
		if tokens[i].TokenHash == hash {
			return &tokens[i]
		}
	}
	return nil
}

func TestUserService_LoginUser(t *testing.T) {
	type input struct {
		Username string
		Password string
	}
	type expected struct {
		success   bool
		errorCode int
	}
	type testCase struct {
		name     string
		input    input
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+-------+---------------------+
	// | Username     | Role  | Note                |
	// +--------------+-------+---------------------+
	// | alice        | User  | active user         |
	// | deleted-user | User  | soft deleted        |
	// | admin-login  | Admin | admin, not allowed  |
	// +--------------+-------+---------------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice", Email: "alice@example.test", Password: "secret123"},
		{Username: "deleted-user", Password: "secret123", DeletedAt: new(time.Now())},
		{Username: "admin-login", Role: "Admin", Password: "secret123"},
	})
	alice := users[0]

	tests := []testCase{
		{
			name:     "logs in with valid credentials",
			input:    input{Username: "alice", Password: "secret123"},
			expected: expected{success: true},
		},
		{
			name:     "logs in twice creating independent token families",
			input:    input{Username: "alice", Password: "secret123"},
			expected: expected{success: true},
		},
		{
			name:     "rejects wrong password",
			input:    input{Username: "alice", Password: "wrong"},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
		{
			name:     "rejects empty password",
			input:    input{Username: "alice", Password: ""},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
		{
			name:     "rejects unknown username",
			input:    input{Username: "nobody", Password: "secret123"},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
		{
			name:     "rejects empty username",
			input:    input{Username: "", Password: "secret123"},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
		{
			name:     "username is case-insensitive",
			input:    input{Username: "ALICE", Password: "secret123"},
			expected: expected{success: true},
		},
		{
			name:     "rejects soft deleted user",
			input:    input{Username: "deleted-user", Password: "secret123"},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
		{
			name:     "rejects admin account on user login",
			input:    input{Username: "admin-login", Password: "secret123"},
			expected: expected{errorCode: http.StatusUnauthorized},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialTokens := f.UserQuery.CountRefreshTokens()
			startTs := helpers.TimeNow()

			got := f.Service.LoginUser(context.Background(), &userSvc.LoginUserIn{
				Trace:    fixture.TestTrace(),
				Username: tt.input.Username,
				Password: tt.input.Password,
			})
			assertEqual(t, "LoginUser() success", tt.expected.success, got.Success)
			assertEqual(t, "LoginUser() error code", tt.expected.errorCode, got.ErrorCode)

			if tt.expected.success == false {
				assertEqual(t, "RefreshTokenCount", initialTokens, f.UserQuery.CountRefreshTokens())
				assertEqual(t, "Token", "", got.Token)
				assertEqual(t, "RefreshToken", "", got.RefreshToken)
				return
			}

			assertEqual(t, "UserID", alice.ID, got.UserID)
			assertEqual(t, "UserRole", "User", got.UserRole)
			assertEqual(t, "FullName", "Test User", got.FullName)
			assertEqual(t, "Username", "alice", got.Username)

			claims := parseUserClaims(t, got.Token)
			assertEqual(t, "claims.ID", alice.ID, claims.ID)
			assertEqual(t, "claims.Email", "alice@example.test", claims.Email)
			assertEqual(t, "claims.Role", "User", claims.Role)
			assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)
			assertWithin(t, "claims.ExpiresAt", startTs.Add(constants.AccessTTL), claims.ExpiresAt.Time, time.Minute)

			assertEqual(t, "RefreshTokenCount", initialTokens+1, f.UserQuery.CountRefreshTokens())
			stored := findTokenByRaw(f.UserQuery.FindRefreshTokensByUserID(alice.ID), got.RefreshToken)
			if stored == nil {
				t.Fatal("refresh token is not stored (hashed) for the user")
			}
			assertNotEmpty(t, "stored FamilyID", stored.FamilyID)
			assertNil(t, "stored UsedAt", stored.UsedAt)
			assertNil(t, "stored RevokedAt", stored.RevokedAt)
			assertWithin(t, "stored ExpireAt", startTs.Add(constants.RefreshTTL), *stored.ExpireAt, time.Minute)
		})
	}
}

func TestUserService_Register(t *testing.T) {
	type input struct {
		Username string
		Email    string
		Password string
		FullName string
		UserRole string
	}
	type expected struct {
		success   bool
		errorCode int
	}
	type testCase struct {
		name     string
		input    input
		expected expected
	}

	f := fixture.NewUserFixture(t)
	f.SeedRole(t, "User")

	// +--------------+-----------------+-----------------------+
	// | Username     | Email           | DeletedAt             |
	// +--------------+-----------------+-----------------------+
	// | taken        | taken@test.com  | NULL                  |
	// | deleted-name | deleted@test.com| NOW		            |
	// +--------------+-----------------+-----------------------+
	f.SeedUsers(t, []fixture.UserRow{
		{Username: "taken", Email: "taken@test.com"},
		{Username: "deleted-name", Email: "deleted@test.com", DeletedAt: new(time.Now())},
	})

	tests := []testCase{
		{
			name:     "registers a new user",
			input:    input{Username: "new-user", Email: "new-user@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{success: true},
		},
		{
			name:     "rejects a role that does not exist",
			input:    input{Username: "new-user2", Email: "new-user2@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "Ghost"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects an empty role",
			input:    input{Username: "new-user2", Email: "new-user2@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: ""},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a duplicate username",
			input:    input{Username: "taken", Email: "other@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusUnprocessableEntity},
		},
		{
			name:     "rejects a username registered by an earlier successful case",
			input:    input{Username: "new-user", Email: "other2@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusUnprocessableEntity},
		},
		{
			name:     "rejects duplicate email without partial changes",
			input:    input{Username: "new-user3", Email: "TAKEN@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusUnprocessableEntity},
		},
		{
			name:     "username of a soft deleted user fails on the unique constraint",
			input:    input{Username: "deleted-name", Email: "fresh@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusInternalServerError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialCount := f.UserQuery.CountUsers()
			startTs := helpers.TimeNow()

			got := f.Service.Register(context.Background(), &userSvc.UserRegisterIn{
				Trace:    fixture.TestTrace(),
				Username: tt.input.Username,
				Email:    tt.input.Email,
				Password: tt.input.Password,
				FullName: tt.input.FullName,
				UserRole: tt.input.UserRole,
			})
			assertEqual(t, "Register() success", tt.expected.success, got.Success)
			assertEqual(t, "Register() error code", tt.expected.errorCode, got.ErrorCode)

			if tt.expected.success == false {
				assertEqual(t, "UserCount", initialCount, f.UserQuery.CountUsers())
				return
			}

			assertEqual(t, "UserCount", initialCount+1, f.UserQuery.CountUsers())
			inserted := f.UserQuery.FindByUsername(tt.input.Username)
			assertNil(t, "inserted DeletedAt", inserted.DeletedAt)
			assertNotEmpty(t, "inserted ExternalID", inserted.ExternalID)
			assertEqual(t, "inserted Email", tt.input.Email, inserted.Email)
			assertEqual(t, "inserted FullName", tt.input.FullName, inserted.FullName)
			assertEqual(t, "inserted Role", tt.input.UserRole, inserted.Role)
			assertTrue(t, "inserted password is hashed", inserted.Password != tt.input.Password)
			assertTrue(t, "inserted password verifies", helpers.VerifyPassword(tt.input.Password, inserted.Password))
			assertTimeAfter(t, "inserted CreatedTs", startTs.Add(-time.Second), inserted.Timestamp.CreatedTs)
		})
	}
}

func TestUserService_GetUser(t *testing.T) {
	type expected struct {
		success    bool
		errorCode  int
		externalID string
		username   string
		email      string
		fullName   string
		role       string
	}
	type testCase struct {
		name     string
		userID   uint
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+--------------+
	// | Username     | DeletedAt    |
	// +--------------+--------------+
	// | alice        | NULL         |
	// | deleted-user | NOW			 |
	// +--------------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice", Email: "alice@test.com"},
		{Username: "deleted-user", DeletedAt: new(time.Now())},
	})

	tests := []testCase{
		{
			name:   "returns an active user",
			userID: users[0].ID,
			expected: expected{
				success:    true,
				externalID: users[0].ExternalID,
				username:   "alice",
				email:      "alice@test.com",
				fullName:   users[0].FullName,
				role:       "User",
			},
		},
		{
			name:     "unknown user id",
			userID:   999999,
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "zero user id",
			userID:   0,
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "soft deleted user is hidden",
			userID:   users[1].ID,
			expected: expected{errorCode: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialCount := f.UserQuery.CountUsers()

			got := f.Service.GetUser(context.Background(), &userSvc.GetUserIn{
				Trace:  fixture.TestTrace(),
				UserID: tt.userID,
			})
			assertEqual(t, "UserCount", initialCount, f.UserQuery.CountUsers())

			if tt.expected.success == false {
				assertNil(t, "GetUser() user", got.User)
				assertFalse(t, "GetUser() success", got.Success)
				assertEqual(t, "GetUser() error code", tt.expected.errorCode, got.ErrorCode)
				return
			}
			assertTrue(t, "GetUser() success", got.Success)
			assertEqual(t, "GetUser() error code", 0, got.ErrorCode)

			assertEqual(t, "GetUser() username", tt.expected.username, got.User.Username)
			assertEqual(t, "GetUser() email", "alice@test.com", got.User.Email)
			assertEqual(t, "GetUser() id", tt.userID, got.User.ID)
			assertEqual(t, "GetUser() externalID", tt.expected.externalID, got.User.ExternalID)
			assertEqual(t, "GetUser() fullName", tt.expected.fullName, got.User.FullName)
			assertEqual(t, "GetUser() role", tt.expected.role, got.User.Role)
		})
	}
}

func TestUserService_InsertFcmToken(t *testing.T) {
	type expected struct {
		success     bool
		errorCode   int
		noOperation bool // token already stored: success, but nothing is written
	}
	type testCase struct {
		name     string
		userID   func(users []*model.User) uint
		token    string
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+--------------+
	// | Username     | DeletedAt    |
	// +--------------+--------------+
	// | alice        | NULL         |
	// | deleted-user | NOW			 |
	// +--------------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice"},
		{Username: "deleted-user", DeletedAt: new(time.Now())},
	})

	tests := []testCase{
		{
			name:     "stores a token for an active user",
			userID:   func(u []*model.User) uint { return u[0].ID },
			token:    "fcm-token-1",
			expected: expected{success: true},
		},
		{
			name:     "stores a second token for the same user",
			userID:   func(u []*model.User) uint { return u[0].ID },
			token:    "fcm-token-2",
			expected: expected{success: true},
		},
		{
			name:     "storing a token the user already has is a no-op",
			userID:   func(u []*model.User) uint { return u[0].ID },
			token:    "fcm-token-1",
			expected: expected{success: true, noOperation: true},
		},
		{
			name:     "unknown user",
			userID:   func(u []*model.User) uint { return 999999 },
			token:    "fcm-token-3",
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "soft deleted user",
			userID:   func(u []*model.User) uint { return u[1].ID },
			token:    "fcm-token-4",
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "token longer than the column limit fails without partial changes",
			userID:   func(u []*model.User) uint { return u[0].ID },
			token:    strings.Repeat("x", 300),
			expected: expected{errorCode: http.StatusInternalServerError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialCount := f.UserQuery.CountFcmTokens()
			userID := tt.userID(users)
			startTs := helpers.TimeNow()

			got := f.Service.InsertFcmToken(context.Background(), &userSvc.InsertFcmTokenIn{
				Trace:  fixture.TestTrace(),
				UserID: userID,
				Token:  tt.token,
			})
			assertEqual(t, "InsertFcmToken() success", tt.expected.success, got.Success)
			assertEqual(t, "InsertFcmToken() error code", tt.expected.errorCode, got.ErrorCode)

			if tt.expected.success == false {
				assertEqual(t, "FcmTokenCount", initialCount, f.UserQuery.CountFcmTokens())
				return
			}

			if tt.expected.noOperation == true {
				assertEqual(t, "FcmTokenCount", initialCount, f.UserQuery.CountFcmTokens())
				return
			}

			assertEqual(t, "FcmTokenCount", initialCount+1, f.UserQuery.CountFcmTokens())
			stored := f.UserQuery.FindFcmTokensByUserID(userID)
			last := stored[len(stored)-1]
			assertEqual(t, "stored token", tt.token, last.FcmToken)
			assertEqual(t, "stored user id", userID, last.UserID)
			assertTimeAfter(t, "stored CreatedTs", startTs.Add(-time.Second), last.Timestamp.CreatedTs)
		})
	}
}

func TestUserService_DeleteFcmTokenBulk(t *testing.T) {
	type expected struct {
		success       bool
		remainingForA []string
		remainingForB []string
	}
	type testCase struct {
		name         string
		tokens       []string
		deleteBefore []string
		expected     expected
	}

	// +------+----------+
	// | User | Tokens   |
	// +------+----------+
	// | A    | a1 a2 a3 |
	// | B    | b1       |
	// +------+----------+
	tests := []testCase{
		{
			name:     "empty list deletes nothing",
			tokens:   []string{},
			expected: expected{success: true, remainingForA: []string{"a1", "a2", "a3"}, remainingForB: []string{"b1"}},
		},
		{
			name:     "unknown tokens delete nothing",
			tokens:   []string{"ghost"},
			expected: expected{success: true, remainingForA: []string{"a1", "a2", "a3"}, remainingForB: []string{"b1"}},
		},
		{
			name:     "deletes only the listed tokens",
			tokens:   []string{"a1", "a2", "ghost"},
			expected: expected{success: true, remainingForA: []string{"a3"}, remainingForB: []string{"b1"}},
		},
		{
			name:         "deleting already deleted tokens is a no-op",
			tokens:       []string{"a1"},
			deleteBefore: []string{"a1"},
			expected:     expected{success: true, remainingForA: []string{"a2", "a3"}, remainingForB: []string{"b1"}},
		},
		{
			name:     "does not delete another user's tokens",
			tokens:   []string{"a3", "b1"},
			expected: expected{success: true, remainingForA: []string{"a1", "a2"}, remainingForB: []string{"b1"}},
		},
	}

	names := func(tokens []model.FcmToken) []string {
		out := []string{}
		for _, tk := range tokens {
			out = append(out, tk.FcmToken)
		}
		return out
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := fixture.NewUserFixture(t)
			users := f.SeedUsers(t, []fixture.UserRow{{Username: "user-a"}, {Username: "user-b"}})
			f.SeedFcmTokens(t, []fixture.FcmTokenRow{
				{UserID: users[0].ID, Token: "a1"},
				{UserID: users[0].ID, Token: "a2"},
				{UserID: users[0].ID, Token: "a3"},
				{UserID: users[1].ID, Token: "b1"},
			})
			if len(tt.deleteBefore) > 0 {
				first := f.Service.DeleteFcmTokenBulk(context.Background(), &userSvc.DeleteFcmTokenBulkIn{
					Trace: fixture.TestTrace(), UserID: users[0].ID, Tokens: tt.deleteBefore,
				})
				assertTrue(t, "initial deletion succeeds", first.Success)
			}
			got := f.Service.DeleteFcmTokenBulk(context.Background(), &userSvc.DeleteFcmTokenBulkIn{
				Trace:  fixture.TestTrace(),
				UserID: users[0].ID,
				Tokens: tt.tokens,
			})
			assertEqual(t, "DeleteFcmTokenBulk() success", tt.expected.success, got.Success)
			assertEqual(t, "DeleteFcmTokenBulk() error code", 0, got.ErrorCode)
			assertEqual(t, "remaining tokens of A", tt.expected.remainingForA, names(f.UserQuery.FindFcmTokensByUserID(users[0].ID)))
			assertEqual(t, "remaining tokens of B", tt.expected.remainingForB, names(f.UserQuery.FindFcmTokensByUserID(users[1].ID)))
		})
	}
}

func TestUserService_GetUserFcmToken(t *testing.T) {
	type expected struct {
		success   bool
		errorCode int
		tokens    []string
	}
	type testCase struct {
		name     string
		userID   func(users []*model.User) uint
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+----------+--------------+
	// | Username     | Tokens   | DeletedAt    |
	// +--------------+----------+--------------+
	// | with-tokens  | t1 t2    | NULL         |
	// | no-tokens    |          | NULL         |
	// | other        | o1       | NULL         |
	// | deleted-user | d1       | NOW	 	    |
	// +--------------+----------+--------------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "with-tokens"},
		{Username: "no-tokens"},
		{Username: "other"},
		{Username: "deleted-user", DeletedAt: new(time.Now())},
	})
	f.SeedFcmTokens(t, []fixture.FcmTokenRow{
		{UserID: users[0].ID, Token: "t1"},
		{UserID: users[0].ID, Token: "t2"},
		{UserID: users[2].ID, Token: "o1"},
		{UserID: users[3].ID, Token: "d1"},
	})

	tests := []testCase{
		{
			name:     "returns only the tokens of the user",
			userID:   func(u []*model.User) uint { return u[0].ID },
			expected: expected{success: true, tokens: []string{"t1", "t2"}},
		},
		{
			name:     "user without tokens returns an empty list",
			userID:   func(u []*model.User) uint { return u[1].ID },
			expected: expected{success: true, tokens: []string{}},
		},
		{
			name:     "unknown user",
			userID:   func(u []*model.User) uint { return 999999 },
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "soft deleted user",
			userID:   func(u []*model.User) uint { return u[3].ID },
			expected: expected{errorCode: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialCount := f.UserQuery.CountFcmTokens()

			got := f.Service.GetUserFcmToken(context.Background(), &userSvc.GetUserFcmTokenIn{
				Trace:  fixture.TestTrace(),
				UserID: tt.userID(users),
			})
			assertEqual(t, "GetUserFcmToken() success", tt.expected.success, got.Success)
			assertEqual(t, "GetUserFcmToken() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "FcmTokenCount", initialCount, f.UserQuery.CountFcmTokens())

			if tt.expected.success == false {
				assertEqual(t, "GetUserFcmToken() tokens", 0, len(got.FcmTokens))
				return
			}
			names := []string{}
			for _, tk := range got.FcmTokens {
				names = append(names, tk.FcmToken)
			}
			slices.Sort(names)
			slices.Sort(tt.expected.tokens)
			assertEqual(t, "GetUserFcmToken() tokens", tt.expected.tokens, names)
		})
	}
}

func TestUserService_Refresh(t *testing.T) {
	type input struct {
		UserId       int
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

	now := helpers.TimeNow()

	// {{User table}}
	// +----------------+-------------------+-----------+
	// | Username       | Email             | DeletedAt |
	// +----------------+-------------------+-----------+
	// | alice      	| alice@test.com	| NULL      |
	// | bob	   		| {randomized}    	| NULL      |
	// | deleted-user 	| {randomized}    	| NOW		|
	// +----------------+-------------------+-----------+
	users := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice", Email: "alice@test.com"},
		{Username: "bob"},
		{Username: "deleted-user", DeletedAt: new(now)},
		{Username: "an-admin", Role: "Admin"},
	})

	// {{RefreshToken table}}
	// +---------------+-------+--------+---------+---------+
	// | Token         | User  | Family | State   |         |
	// +---------------+-------+--------+---------+---------+
	// | valid         | alice | fam-ok | valid   |         |
	// | expired       | alice | fam-ex | expired |         |
	// | revoked       | alice | fam-rv | revoked |         |
	// | used          | alice | fam-us | used    |         |
	// | sibling       | alice | fam-us | valid   |         |
	// | bob-token     | bob   | fam-bo | valid   |         |
	// | deleted-token | del.  | fam-dl | valid   |         |
	// +---------------+-------+--------+---------+---------+
	f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: users[0].ID, Token: "valid", Family: "fam-ok"},
		{UserID: users[0].ID, Token: "expired", Family: "fam-ex", ExpireAt: now.Add(-time.Hour)},
		{UserID: users[0].ID, Token: "revoked", Family: "fam-rv", RevokedAt: new(now)},
		{UserID: users[0].ID, Token: "used", Family: "fam-us", UsedAt: new(now)},
		{UserID: users[0].ID, Token: "sibling", Family: "fam-us"},
		{UserID: users[1].ID, Token: "bob-token", Family: "fam-bo"},
		{UserID: users[2].ID, Token: "deleted-token", Family: "fam-dl"},
		{UserID: users[3].ID, Token: "admin-token", Family: "fam-ad"},
	})

	tests := []testCase{
		{
			name:     "rotates a valid refresh token",
			input:    input{UserId: int(users[0].ID), RefreshToken: "valid"},
			expected: expected{success: true},
		},

		{
			name:     "replaying a consumed token revokes its whole family",
			input:    input{UserId: int(users[0].ID), RefreshToken: "valid"},
			expected: expected{errorCode: http.StatusForbidden, revokedFamily: "fam-ok"},
		},
		{
			name:     "reusing a used token revokes the whole family",
			input:    input{UserId: int(users[0].ID), RefreshToken: "used"},
			expected: expected{errorCode: http.StatusForbidden, revokedFamily: "fam-us"},
		},
		{
			name:     "rejects an expired token",
			input:    input{UserId: int(users[0].ID), RefreshToken: "expired"},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "rejects a revoked token",
			input:    input{UserId: int(users[0].ID), RefreshToken: "revoked"},
			expected: expected{errorCode: http.StatusForbidden},
		},
		{
			name:     "rejects an unknown token",
			input:    input{UserId: int(users[0].ID), RefreshToken: "ghost"},
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "rejects an empty token",
			input:    input{UserId: int(users[0].ID), RefreshToken: ""},
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "rejects an admin's refresh token",
			input:    input{UserId: int(users[3].ID), RefreshToken: "admin-token"},
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "rejects a token whose owner is soft deleted",
			input:    input{UserId: int(users[2].ID), RefreshToken: "deleted-token"},
			expected: expected{errorCode: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			initialCount := f.UserQuery.CountRefreshTokens()
			before := f.UserQuery.FindRefreshTokensByUserID(uint(tt.input.UserId))
			startTs := helpers.TimeNow()

			got := f.Service.Refresh(context.Background(), &userSvc.RefreshIn{
				Trace:        fixture.TestTrace(),
				RefreshToken: tt.input.RefreshToken,
			})
			assertEqual(t, "Refresh() success", tt.expected.success, got.Success)
			assertEqual(t, "Refresh() error code", tt.expected.errorCode, got.ErrorCode)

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
				// Nothing else changed: usage and revocation state are identical.
				for i := range before {
					assertEqual(t, "UsedAt unchanged", before[i].UsedAt == nil, after[i].UsedAt == nil)
					assertEqual(t, "RevokedAt unchanged", before[i].RevokedAt == nil, after[i].RevokedAt == nil)
				}
				return
			}

			assertEqual(t, "RefreshTokenCount", initialCount+1, f.UserQuery.CountRefreshTokens())
			assertEqual(t, "ExpireIn", int(constants.AccessTTL.Seconds()), got.ExpireIn)

			claims := parseUserClaims(t, got.AccessToken)
			assertEqual(t, "claims.ID", uint(tt.input.UserId), claims.ID)
			assertEqual(t, "claims.Email", "alice@test.com", claims.Email)
			assertEqual(t, "claims.Role", "User", claims.Role)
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
