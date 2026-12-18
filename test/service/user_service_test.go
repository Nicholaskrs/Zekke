package service_test

import (
	"context"
	"maps"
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

	// unknownID is an ID no seeded row has.
	unknownID = 999999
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

// assertNewRefreshToken checks a refresh token row the call inserted: it belongs
// to userID, stores the hash of the raw token the call returned, is unused and
// unrevoked, and expires RefreshTTL after the call.
func assertNewRefreshToken(t *testing.T, startAt time.Time, row model.RefreshToken, userID uint, rawToken string) {
	t.Helper()
	assertEqual(t, "new token UserID", userID, row.UserID)
	assertEqual(t, "new token TokenHash", helpers.HashToken(rawToken), row.TokenHash)
	assertNotEmpty(t, "new token FamilyID", row.FamilyID)
	assertNil(t, "new token UsedAt", row.UsedAt)
	assertNil(t, "new token RevokedAt", row.RevokedAt)
	assertTimeNotBefore(t, "new token ExpireAt", startAt.Add(constants.RefreshTTL), row.ExpireAt)
	assertTimeNotBefore(t, "new token CreatedTs", startAt, row.Timestamp.CreatedTs)
	assertTimeNotBefore(t, "new token LastUpdatedTs", startAt, row.Timestamp.LastUpdatedTs)
}

// expectUsed checks that the call consumed a refresh token and returns the row
// it should now be: before, with UsedAt and LastUpdatedTs set by the call.
func expectUsed(t *testing.T, startAt time.Time, before, after model.RefreshToken) model.RefreshToken {
	t.Helper()
	assertTimeNotBefore(t, "UsedAt", startAt, after.UsedAt)
	assertTimeNotBefore(t, "LastUpdatedTs", startAt, after.Timestamp.LastUpdatedTs)
	before.UsedAt = after.UsedAt
	before.Timestamp = &model.Timestamp{CreatedTs: before.Timestamp.CreatedTs, LastUpdatedTs: after.Timestamp.LastUpdatedTs}
	return before
}

// expectRevoked checks that the call revoked a refresh token and returns the row
// it should now be: before, with RevokedAt and LastUpdatedTs set by the call.
func expectRevoked(t *testing.T, startAt time.Time, before, after model.RefreshToken) model.RefreshToken {
	t.Helper()
	assertTimeNotBefore(t, "RevokedAt", startAt, after.RevokedAt)
	assertTimeNotBefore(t, "LastUpdatedTs", startAt, after.Timestamp.LastUpdatedTs)
	before.RevokedAt = after.RevokedAt
	before.Timestamp = &model.Timestamp{CreatedTs: before.Timestamp.CreatedTs, LastUpdatedTs: after.Timestamp.LastUpdatedTs}
	return before
}

// findTokenByRaw returns the stored refresh token whose hash matches the raw token.
func findTokenByRaw(tokens map[uint]model.RefreshToken, raw string) *model.RefreshToken {
	hash := helpers.HashToken(raw)
	for _, tk := range tokens {
		if tk.TokenHash == hash {
			return &tk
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
		user      *model.User // the account that logs in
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
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice", Email: "alice@example.test", Password: "secret123"},
		{Username: "deleted-user", Password: "secret123", DeletedAt: new(helpers.TimeNow())},
		{Username: "admin-login", Role: "Admin", Password: "secret123"},
	})

	tests := []testCase{
		{
			name:     "logs in with valid credentials",
			input:    input{Username: "alice", Password: "secret123"},
			expected: expected{success: true, user: seedUsers[0]},
		},
		{
			name:     "logs in twice creating independent token families",
			input:    input{Username: "alice", Password: "secret123"},
			expected: expected{success: true, user: seedUsers[0]},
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
			expected: expected{success: true, user: seedUsers[0]},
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
			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.Service.LoginUser(context.Background(), &userSvc.LoginUserIn{
				Trace:    fixture.TestTrace(),
				Username: tt.input.Username,
				Password: tt.input.Password,
			})
			assertEqual(t, "LoginUser() success", tt.expected.success, got.Success)
			assertEqual(t, "LoginUser() error code", tt.expected.errorCode, got.ErrorCode)

			// 3. Check everything that might have changed.
			afterTokens := f.UserQuery.GetAllRefreshTokens()
			wantTokens := maps.Clone(beforeTokens)
			if tt.expected.success == true {
				assertEqual(t, "UserID", tt.expected.user.ID, got.UserID)
				assertEqual(t, "UserRole", tt.expected.user.Role, got.UserRole)
				assertEqual(t, "FullName", tt.expected.user.FullName, got.FullName)
				assertEqual(t, "Username", tt.expected.user.Username, got.Username)

				claims := parseUserClaims(t, got.Token)
				assertEqual(t, "claims.ID", tt.expected.user.ID, claims.ID)
				assertEqual(t, "claims.Email", tt.expected.user.Email, claims.Email)
				assertEqual(t, "claims.Role", tt.expected.user.Role, claims.Role)
				assertEqual(t, "claims.Issuer", testJwtIssuer, claims.Issuer)
				assertWithin(t, "claims.ExpiresAt", startAt.Add(constants.AccessTTL), claims.ExpiresAt.Time, time.Minute)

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

	// +--------------+------------------+-----------+
	// | Username     | Email            | DeletedAt |
	// +--------------+------------------+-----------+
	// | taken        | taken@test.com   | NULL      |
	// | deleted-name | deleted@test.com | NOW       |
	// +--------------+------------------+-----------+
	f.SeedUsers(t, []fixture.UserRow{
		{Username: "taken", Email: "taken@test.com"},
		{Username: "deleted-name", Email: "deleted@test.com", DeletedAt: new(helpers.TimeNow())},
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
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects a username registered by an earlier successful case",
			input:    input{Username: "new-user", Email: "other2@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "rejects duplicate email without partial changes",
			input:    input{Username: "new-user3", Email: "TAKEN@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "username of a soft deleted user fails on the unique constraint",
			input:    input{Username: "deleted-name", Email: "fresh@test.com", Password: "helloWorld", FullName: "John Smith", UserRole: "User"},
			expected: expected{errorCode: http.StatusInternalServerError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeRoles := f.UserQuery.GetAllRoles()
			startAt := helpers.TimeNow()

			// 2. Run it.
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

			// 3. Check everything that might have changed.
			afterUsers := f.UserQuery.GetAllUsers()
			wantUsers := maps.Clone(beforeUsers)
			if tt.expected.success == true {
				inserted := insertedRows(beforeUsers, afterUsers)
				assertEqual(t, "inserted users", 1, len(inserted))
				user := inserted[0]
				assertNotEmpty(t, "inserted ExternalID", user.ExternalID)
				assertEqual(t, "inserted Username", tt.input.Username, user.Username)
				assertEqual(t, "inserted Email", tt.input.Email, user.Email)
				assertTrue(t, "inserted password verifies", helpers.VerifyPassword(tt.input.Password, user.Password))
				assertEqual(t, "inserted FullName", tt.input.FullName, user.FullName)
				assertEqual(t, "inserted Role", tt.input.UserRole, user.Role)
				assertNil(t, "inserted DeletedAt", user.DeletedAt)
				assertTimeNotBefore(t, "inserted CreatedTs", startAt, user.Timestamp.CreatedTs)
				assertTimeNotBefore(t, "inserted LastUpdatedTs", startAt, user.Timestamp.LastUpdatedTs)
				wantUsers[user.ID] = user
			}
			assertEqual(t, "users", wantUsers, afterUsers)
			assertEqual(t, "roles", beforeRoles, f.UserQuery.GetAllRoles())
		})
	}
}

func TestUserService_GetUser(t *testing.T) {
	type expected struct {
		success   bool
		errorCode int
		user      *model.User
	}
	type testCase struct {
		name     string
		userID   uint
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+-----------+
	// | Username     | DeletedAt |
	// +--------------+-----------+
	// | alice        | NULL      |
	// | deleted-user | NOW       |
	// +--------------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice", Email: "alice@test.com"},
		{Username: "deleted-user", DeletedAt: new(helpers.TimeNow())},
	})

	tests := []testCase{
		{
			name:     "returns an active user",
			userID:   seedUsers[0].ID,
			expected: expected{success: true, user: seedUsers[0]},
		},
		{
			name:     "unknown user id",
			userID:   unknownID,
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "zero user id",
			userID:   0,
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "soft deleted user is hidden",
			userID:   seedUsers[1].ID,
			expected: expected{errorCode: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()

			// 2. Run it.
			got := f.Service.GetUser(context.Background(), &userSvc.GetUserIn{
				Trace:  fixture.TestTrace(),
				UserID: tt.userID,
			})
			assertEqual(t, "GetUser() success", tt.expected.success, got.Success)
			assertEqual(t, "GetUser() error code", tt.expected.errorCode, got.ErrorCode)

			// 3. Check everything that might have changed.
			if tt.expected.success == true {
				assertEqual(t, "GetUser() id", tt.expected.user.ID, got.User.ID)
				assertEqual(t, "GetUser() externalID", tt.expected.user.ExternalID, got.User.ExternalID)
				assertEqual(t, "GetUser() username", tt.expected.user.Username, got.User.Username)
				assertEqual(t, "GetUser() email", tt.expected.user.Email, got.User.Email)
				assertEqual(t, "GetUser() fullName", tt.expected.user.FullName, got.User.FullName)
				assertEqual(t, "GetUser() role", tt.expected.user.Role, got.User.Role)
			} else {
				assertNil(t, "GetUser() user", got.User)
			}
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}

func TestUserService_InsertFcmToken(t *testing.T) {
	type expected struct {
		success   bool
		errorCode int
		inserted  bool // false for a token the user already has: success, but nothing is written
	}
	type testCase struct {
		name     string
		userID   uint
		token    string
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+-----------+
	// | Username     | DeletedAt |
	// +--------------+-----------+
	// | alice        | NULL      |
	// | deleted-user | NOW       |
	// +--------------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice"},
		{Username: "deleted-user", DeletedAt: new(helpers.TimeNow())},
	})

	tests := []testCase{
		{
			name:     "stores a token for an active user",
			userID:   seedUsers[0].ID,
			token:    "fcm-token-1",
			expected: expected{success: true, inserted: true},
		},
		{
			name:     "stores a second token for the same user",
			userID:   seedUsers[0].ID,
			token:    "fcm-token-2",
			expected: expected{success: true, inserted: true},
		},
		{
			name:     "storing a token the user already has is a no-op",
			userID:   seedUsers[0].ID,
			token:    "fcm-token-1",
			expected: expected{success: true},
		},
		{
			name:     "unknown user",
			userID:   unknownID,
			token:    "fcm-token-3",
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "soft deleted user",
			userID:   seedUsers[1].ID,
			token:    "fcm-token-4",
			expected: expected{errorCode: http.StatusNotFound},
		},
		{
			name:     "token longer than the column limit fails without partial changes",
			userID:   seedUsers[0].ID,
			token:    strings.Repeat("x", 300),
			expected: expected{errorCode: http.StatusInternalServerError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllFcmTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.Service.InsertFcmToken(context.Background(), &userSvc.InsertFcmTokenIn{
				Trace:  fixture.TestTrace(),
				UserID: tt.userID,
				Token:  tt.token,
			})
			assertEqual(t, "InsertFcmToken() success", tt.expected.success, got.Success)
			assertEqual(t, "InsertFcmToken() error code", tt.expected.errorCode, got.ErrorCode)

			// 3. Check everything that might have changed.
			afterTokens := f.UserQuery.GetAllFcmTokens()
			wantTokens := maps.Clone(beforeTokens)
			if tt.expected.inserted == true {
				inserted := insertedRows(beforeTokens, afterTokens)
				assertEqual(t, "inserted fcm tokens", 1, len(inserted))
				token := inserted[0]
				assertEqual(t, "inserted UserID", tt.userID, token.UserID)
				assertEqual(t, "inserted FcmToken", tt.token, token.FcmToken)
				assertTimeNotBefore(t, "inserted CreatedTs", startAt, token.Timestamp.CreatedTs)
				assertTimeNotBefore(t, "inserted LastUpdatedTs", startAt, token.Timestamp.LastUpdatedTs)
				wantTokens[token.ID] = token
			}
			assertEqual(t, "fcm tokens", wantTokens, afterTokens)
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}

func TestUserService_DeleteFcmTokenBulk(t *testing.T) {
	type expected struct {
		success   bool
		errorCode int
		deleted   []uint // IDs of the rows the call deletes
	}
	type testCase struct {
		name     string
		userID   uint
		tokens   []string
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------+----------+
	// | User   | Tokens   |
	// +--------+----------+
	// | user-a | a1 a2 a3 |
	// | user-b | b1       |
	// +--------+----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{{Username: "user-a"}, {Username: "user-b"}})
	seedFcmTokens := f.SeedFcmTokens(t, []fixture.FcmTokenRow{
		{UserID: seedUsers[0].ID, Token: "a1"},
		{UserID: seedUsers[0].ID, Token: "a2"},
		{UserID: seedUsers[0].ID, Token: "a3"},
		{UserID: seedUsers[1].ID, Token: "b1"},
	})

	// Cases are sequential: the no-op case deletes what an earlier case already deleted.
	tests := []testCase{
		{
			name:     "rejects a zero user id",
			userID:   0,
			tokens:   []string{"a1"},
			expected: expected{errorCode: http.StatusBadRequest},
		},
		{
			name:     "empty list deletes nothing",
			userID:   seedUsers[0].ID,
			tokens:   []string{},
			expected: expected{success: true},
		},
		{
			name:     "unknown tokens delete nothing",
			userID:   seedUsers[0].ID,
			tokens:   []string{"ghost"},
			expected: expected{success: true},
		},
		{
			name:     "does not delete another user's tokens",
			userID:   seedUsers[0].ID,
			tokens:   []string{"b1"},
			expected: expected{success: true},
		},
		{
			name:     "deletes only the listed tokens",
			userID:   seedUsers[0].ID,
			tokens:   []string{"a1", "a2", "ghost"},
			expected: expected{success: true, deleted: []uint{seedFcmTokens[0].ID, seedFcmTokens[1].ID}},
		},
		{
			name:     "deleting already deleted tokens is a no-op",
			userID:   seedUsers[0].ID,
			tokens:   []string{"a1"},
			expected: expected{success: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Previous data.
			beforeTokens := f.UserQuery.GetAllFcmTokens()

			// 2. Run it.
			got := f.Service.DeleteFcmTokenBulk(context.Background(), &userSvc.DeleteFcmTokenBulkIn{
				Trace:  fixture.TestTrace(),
				UserID: tt.userID,
				Tokens: tt.tokens,
			})
			assertEqual(t, "DeleteFcmTokenBulk() success", tt.expected.success, got.Success)
			assertEqual(t, "DeleteFcmTokenBulk() error code", tt.expected.errorCode, got.ErrorCode)

			// 3. Check everything that might have changed.
			wantTokens := maps.Clone(beforeTokens)
			for _, id := range tt.expected.deleted {
				delete(wantTokens, id)
			}
			assertEqual(t, "fcm tokens", wantTokens, f.UserQuery.GetAllFcmTokens())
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
		userID   uint
		expected expected
	}

	f := fixture.NewUserFixture(t)

	// +--------------+--------+-----------+
	// | Username     | Tokens | DeletedAt |
	// +--------------+--------+-----------+
	// | with-tokens  | t1 t2  | NULL      |
	// | no-tokens    |        | NULL      |
	// | other        | o1     | NULL      |
	// | deleted-user | d1     | NOW       |
	// +--------------+--------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "with-tokens"},
		{Username: "no-tokens"},
		{Username: "other"},
		{Username: "deleted-user", DeletedAt: new(helpers.TimeNow())},
	})
	f.SeedFcmTokens(t, []fixture.FcmTokenRow{
		{UserID: seedUsers[0].ID, Token: "t1"},
		{UserID: seedUsers[0].ID, Token: "t2"},
		{UserID: seedUsers[2].ID, Token: "o1"},
		{UserID: seedUsers[3].ID, Token: "d1"},
	})

	tests := []testCase{
		{
			name:     "returns only the tokens of the user",
			userID:   seedUsers[0].ID,
			expected: expected{success: true, tokens: []string{"t1", "t2"}},
		},
		{
			name:     "user without tokens returns an empty list",
			userID:   seedUsers[1].ID,
			expected: expected{success: true, tokens: []string{}},
		},
		{
			name:     "unknown user",
			userID:   unknownID,
			expected: expected{errorCode: http.StatusNotFound, tokens: []string{}},
		},
		{
			name:     "soft deleted user",
			userID:   seedUsers[3].ID,
			expected: expected{errorCode: http.StatusNotFound, tokens: []string{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllFcmTokens()

			// 2. Run it.
			got := f.Service.GetUserFcmToken(context.Background(), &userSvc.GetUserFcmTokenIn{
				Trace:  fixture.TestTrace(),
				UserID: tt.userID,
			})
			assertEqual(t, "GetUserFcmToken() success", tt.expected.success, got.Success)
			assertEqual(t, "GetUserFcmToken() error code", tt.expected.errorCode, got.ErrorCode)

			names := []string{}
			for _, tk := range got.FcmTokens {
				names = append(names, tk.FcmToken)
			}
			slices.Sort(names)
			assertEqual(t, "GetUserFcmToken() tokens", tt.expected.tokens, names)

			// 3. Check everything that might have changed.
			assertEqual(t, "fcm tokens", beforeTokens, f.UserQuery.GetAllFcmTokens())
			assertEqual(t, "users", beforeUsers, f.UserQuery.GetAllUsers())
		})
	}
}

func TestUserService_Refresh(t *testing.T) {
	type expected struct {
		success       bool
		errorCode     int
		user          *model.User // the owner of the token, on success
		usedToken     uint        // ID of the token the call consumes, on success
		revokedFamily string      // family whose tokens the call revokes
	}
	type testCase struct {
		name         string
		refreshToken string
		expected     expected
	}

	f := fixture.NewUserFixture(t)

	now := helpers.TimeNow()

	// {{User table}}
	// +--------------+----------------+-------+-----------+
	// | Username     | Email          | Role  | DeletedAt |
	// +--------------+----------------+-------+-----------+
	// | alice        | alice@test.com | User  | NULL      |
	// | bob          | {randomized}   | User  | NULL      |
	// | deleted-user | {randomized}   | User  | NOW       |
	// | an-admin     | {randomized}   | Admin | NULL      |
	// +--------------+----------------+-------+-----------+
	seedUsers := f.SeedUsers(t, []fixture.UserRow{
		{Username: "alice", Email: "alice@test.com"},
		{Username: "bob"},
		{Username: "deleted-user", DeletedAt: new(now)},
		{Username: "an-admin", Role: "Admin"},
	})

	// {{RefreshToken table}}
	// +---------------+--------------+--------+---------+
	// | Token         | User         | Family | State   |
	// +---------------+--------------+--------+---------+
	// | valid         | alice        | fam-ok | valid   |
	// | expired       | alice        | fam-ex | expired |
	// | revoked       | alice        | fam-rv | revoked |
	// | used          | alice        | fam-us | used    |
	// | sibling       | alice        | fam-us | valid   |
	// | bob-token     | bob          | fam-bo | valid   |
	// | deleted-token | deleted-user | fam-dl | valid   |
	// | admin-token   | an-admin     | fam-ad | valid   |
	// +---------------+--------------+--------+---------+
	seedRefreshTokens := f.SeedRefreshTokens(t, []fixture.RefreshTokenRow{
		{UserID: seedUsers[0].ID, Token: "valid", Family: "fam-ok"},
		{UserID: seedUsers[0].ID, Token: "expired", Family: "fam-ex", ExpireAt: now.Add(-time.Hour)},
		{UserID: seedUsers[0].ID, Token: "revoked", Family: "fam-rv", RevokedAt: new(now)},
		{UserID: seedUsers[0].ID, Token: "used", Family: "fam-us", UsedAt: new(now)},
		{UserID: seedUsers[0].ID, Token: "sibling", Family: "fam-us"},
		{UserID: seedUsers[1].ID, Token: "bob-token", Family: "fam-bo"},
		{UserID: seedUsers[2].ID, Token: "deleted-token", Family: "fam-dl"},
		{UserID: seedUsers[3].ID, Token: "admin-token", Family: "fam-ad"},
	})

	// Cases are sequential: the replay case depends on the rotation before it, and
	// also revokes the token that rotation inserted.
	tests := []testCase{
		{
			name:         "rotates a valid refresh token",
			refreshToken: "valid",
			expected:     expected{success: true, user: seedUsers[0], usedToken: seedRefreshTokens[0].ID},
		},
		{
			name:         "replaying a consumed token revokes its whole family",
			refreshToken: "valid",
			expected:     expected{errorCode: http.StatusForbidden, revokedFamily: "fam-ok"},
		},
		{
			name:         "reusing a used token revokes the whole family",
			refreshToken: "used",
			expected:     expected{errorCode: http.StatusForbidden, revokedFamily: "fam-us"},
		},
		{
			name:         "rejects an expired token",
			refreshToken: "expired",
			expected:     expected{errorCode: http.StatusForbidden},
		},
		{
			name:         "rejects a revoked token",
			refreshToken: "revoked",
			expected:     expected{errorCode: http.StatusForbidden},
		},
		{
			name:         "rejects an unknown token",
			refreshToken: "ghost",
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects an empty token",
			refreshToken: "",
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects an admin's refresh token",
			refreshToken: "admin-token",
			expected:     expected{errorCode: http.StatusNotFound},
		},
		{
			name:         "rejects a token whose owner is soft deleted",
			refreshToken: "deleted-token",
			expected:     expected{errorCode: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.Service.Refresh(context.Background(), &userSvc.RefreshIn{
				Trace:        fixture.TestTrace(),
				RefreshToken: tt.refreshToken,
			})
			assertEqual(t, "Refresh() success", tt.expected.success, got.Success)
			assertEqual(t, "Refresh() error code", tt.expected.errorCode, got.ErrorCode)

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
				claims := parseUserClaims(t, got.AccessToken)
				assertEqual(t, "claims.ID", tt.expected.user.ID, claims.ID)
				assertEqual(t, "claims.Email", tt.expected.user.Email, claims.Email)
				assertEqual(t, "claims.Role", tt.expected.user.Role, claims.Role)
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
