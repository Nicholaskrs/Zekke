package fixture

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"template-go/base/helpers"
	"template-go/data/model"
	permissionSvc "template-go/modules/permission/svc"
	userRepo "template-go/modules/user/repository"
	userSvc "template-go/modules/user/svc"
	"template-go/test/mocks"
)

// =====================================================================
// Fixtures
// =====================================================================

type UserFixture struct {
	db                *gorm.DB
	Service           userSvc.UserService
	AdminService      userSvc.UserAdminService
	PermissionService *mocks.PermissionAdminServiceMock
	UserQuery         *UserQuery
}

func NewUserFixture(t *testing.T) *UserFixture {
	t.Helper()
	db, cfg := NewTestDatabase(t)
	storage := userRepo.NewUserStorage(db)
	permissionService := &mocks.PermissionAdminServiceMock{
		// The admin's group is read through the permission service. By default answer
		// from the seeded user_privilege_groups table, as the real service does; tests
		// can replace this to simulate failures.
		GetAdminGroupPrivilegeFunc: func(ctx context.Context, in *permissionSvc.GetAdminGroupPrivilegeIn) *permissionSvc.GetAdminGroupPrivilegeOut {
			var group string
			if err := db.Model(&model.UserPrivilegeGroup{}).
				Where("user_id = ?", in.UserAdminId).
				Select("privilege_group_code").
				Scan(&group).Error; err != nil {
				t.Fatal(err)
			}
			out := &permissionSvc.GetAdminGroupPrivilegeOut{AdminPrivilegeGroup: group}
			out.Success = true
			return out
		},
	}
	return &UserFixture{
		db:                db,
		Service:           userSvc.NewUserService(*storage, testConfig(cfg)),
		AdminService:      userSvc.NewUserAdminService(*storage, permissionService, testConfig(cfg)),
		PermissionService: permissionService,
		UserQuery:         NewUserQuery(t, db),
	}
}

// =====================================================================
// Users
// =====================================================================

// UserRow describes one user. Empty fields fall back to defaults.
type UserRow struct {
	Username     string
	Email        string
	Role         string
	PasswordHash string
	Password     string     // raw password; hashed when PasswordHash is empty
	DeletedAt    *time.Time // set to soft-delete the user
}

// SeedUser creates one user.
//
//	seedUser(t, db, userRow{})                  // all defaults
//	seedUser(t, db, userRow{Role: "Admin"})
func (u *UserFixture) SeedUser(t *testing.T, row UserRow) *model.User {
	t.Helper()

	passwordHash := row.PasswordHash
	if passwordHash == "" && row.Password != "" {
		hash, err := helpers.HashPassword(row.Password)
		if err != nil {
			t.Fatalf("hash seed password: %v", err)
		}
		passwordHash = hash
	}

	user := &model.User{
		ExternalID: uuid.NewString(),
		Username:   orDefault(row.Username, "user-"+shortID()),
		Email:      orDefault(row.Email, "user-"+shortID()+"@example.test"),
		Password:   orDefault(passwordHash, "unused"),
		FullName:   "Test User",
		Role:       orDefault(row.Role, "User"),
		DeletedAt:  row.DeletedAt,
	}
	mustCreate(t, u.db, user, "user")

	return user
}

// SeedUsers creates one user per row, in order, and returns them in the same
// order so tests can refer to them by index.
func (u *UserFixture) SeedUsers(t *testing.T, rows []UserRow) []*model.User {
	t.Helper()

	users := make([]*model.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, u.SeedUser(t, row))
	}
	return users
}

// =====================================================================
// Refresh tokens
// =====================================================================

// RefreshTokenRow describes one refresh token. Empty fields fall back to
// defaults: random token and family, expiring in one hour, not used.
type RefreshTokenRow struct {
	UserID    uint
	Token     string // raw token; it is hashed before being stored
	Family    string
	ExpireAt  time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
}

// SeedRefreshToken creates one refresh token.
func (u *UserFixture) SeedRefreshToken(t *testing.T, row RefreshTokenRow) *model.RefreshToken {
	t.Helper()
	currTime := helpers.TimeNow()

	expireAt := row.ExpireAt
	if expireAt.IsZero() {
		expireAt = currTime.Add(time.Hour)
	}

	token := &model.RefreshToken{
		UserID:    row.UserID,
		FamilyID:  orDefault(row.Family, uuid.NewString()),
		TokenHash: helpers.HashToken(orDefault(row.Token, uuid.NewString())),
		ExpireAt:  &expireAt,
		UsedAt:    row.UsedAt,
		RevokedAt: row.RevokedAt,
		Timestamp: &model.Timestamp{
			CreatedTs:     currTime,
			LastUpdatedTs: currTime,
		},
	}

	mustCreate(t, u.db, token, "refresh token")
	return token
}

// SeedRefreshTokens creates a batch of refresh tokens, in order.
func (u *UserFixture) SeedRefreshTokens(t *testing.T, rows []RefreshTokenRow) []*model.RefreshToken {
	t.Helper()

	tokens := make([]*model.RefreshToken, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, u.SeedRefreshToken(t, row))
	}
	return tokens
}

// =====================================================================
// FCM tokens
// =====================================================================

// FcmTokenRow describes one FCM token owned by a user.
type FcmTokenRow struct {
	UserID uint
	Token  string
}

// SeedFcmTokens creates one FCM token per row, in order.
func (u *UserFixture) SeedFcmTokens(t *testing.T, rows []FcmTokenRow) []*model.FcmToken {
	t.Helper()

	currTime := helpers.TimeNow()
	tokens := make([]*model.FcmToken, 0, len(rows))
	for _, row := range rows {
		token := &model.FcmToken{
			UserID:   row.UserID,
			FcmToken: row.Token,
			Timestamp: &model.Timestamp{
				CreatedTs:     currTime,
				LastUpdatedTs: currTime,
			},
		}
		mustCreate(t, u.db, token, "fcm token")
		tokens = append(tokens, token)
	}
	return tokens
}

// =====================================================================
// Admin privilege groups
// =====================================================================

// SeedAdminPrivilegeGroup assigns an existing privilege group to a user.
func (u *UserFixture) SeedAdminPrivilegeGroup(t *testing.T, userID uint, group string) {
	t.Helper()
	mustCreate(t, u.db, &model.UserPrivilegeGroup{UserID: userID, PrivilegeGroupCode: group}, "user privilege group")
}

// =====================================================================
// Roles
// =====================================================================

// SeedRole creates a user role that Register accepts.
func (u *UserFixture) SeedRole(t *testing.T, code string) {
	t.Helper()

	currTime := helpers.TimeNow()
	mustCreate(t, u.db, &model.Role{
		Code:        code,
		Description: code,
		Timestamp:   &model.Timestamp{CreatedTs: currTime, LastUpdatedTs: currTime},
	}, "role")
}
