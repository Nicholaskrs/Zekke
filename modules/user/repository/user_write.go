package user

import (
	"context"
	"template-go/base/helpers"
	"template-go/core/telemetry/trace"
	"template-go/data/model"

	"gorm.io/gorm/clause"

	"gorm.io/gorm"
)

type UserRepositoryWrite struct {
	*UserRepositoryRead
	transaction *gorm.DB
}

// Commit is used to commit database changes.
func (w *UserRepositoryWrite) Commit(ctx context.Context) error {
	ctx, span := trace.Tracer("Zekke").Start(ctx, "UserCommitTx")
	defer span.End()
	if err := w.transaction.Commit().Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

// Rollback is used to rollback database changes.
func (w *UserRepositoryWrite) Rollback(ctx context.Context) {
	ctx, span := trace.Tracer("Zekke").Start(ctx, "UserRollbackTx")
	defer span.End()
	w.transaction.Rollback()
}

func (w *UserRepositoryWrite) LockUser(userId uint) (*model.User, error) {
	var user model.User
	if err := w.transaction.Clauses(
		clause.Locking{
			Strength: "UPDATE",
		},
	).Where("id = ?", userId).First(&user).Error; err != nil {
		return nil, helpers.Wrap(err)
	}
	return &user, nil
}

// CreateUser used to insert new row data. It returns inserted ID and error
func (w *UserRepositoryWrite) CreateUser(param *model.User) (uint, error) {
	if err := w.transaction.Create(&param).Error; err != nil {
		return 0, helpers.Wrap(err)
	}
	return param.ID, nil
}

func (w *UserRepositoryWrite) UpdateUser(param *model.User) error {
	if err := w.transaction.Model(param).Where("id = ?", param.ID).Updates(param).Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

func (w *UserRepositoryWrite) DeleteUserByID(id uint) error {
	result := w.transaction.Model(&model.User{}).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Update("deleted_at", gorm.Expr("now()"))
	if result.Error != nil {
		return helpers.Wrap(result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return w.RevokeRefreshTokenByUserID(id)
}

// UpsertUserPrivilegeGroup assigns a privilege group to a user, replacing any previous one.
func (w *UserRepositoryWrite) UpsertUserPrivilegeGroup(userID uint, privilegeGroupCode string) error {
	if err := w.transaction.
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"privilege_group_code"}),
		}).
		Create(&model.UserPrivilegeGroup{UserID: userID, PrivilegeGroupCode: privilegeGroupCode}).Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

// CreateFcmToken stores a user's FCM token; storing a token the user already has is a no-op.
func (w *UserRepositoryWrite) CreateFcmToken(param *model.FcmToken) error {
	if err := w.transaction.Clauses(clause.OnConflict{DoNothing: true}).Create(param).Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

// DeleteFcmTokenBulk deletes the given tokens that belong to userID.
func (w *UserRepositoryWrite) DeleteFcmTokenBulk(userID uint, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}
	if err := w.transaction.Where("user_id = ?", userID).Where("fcm_token IN (?)", tokens).Delete(&model.FcmToken{}).Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

func (w *UserRepositoryWrite) InsertRefreshToken(param *model.RefreshToken) error {
	if err := w.transaction.Create(param).Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

// LockRefreshToken finds a refresh token by its hash and locks the row for update.
func (w *UserRepositoryWrite) LockRefreshToken(tokenHash string) (*model.RefreshToken, error) {
	var refreshToken model.RefreshToken
	if err := w.transaction.Clauses(
		clause.Locking{
			Strength: "UPDATE",
		},
	).
		Where("token_hash = ?", tokenHash).
		First(&refreshToken).Error; err != nil {
		return nil, helpers.Wrap(err)
	}
	return &refreshToken, nil
}

func (w *UserRepositoryWrite) UseRefreshToken(id int) error {
	var refreshToken model.RefreshToken
	if err := w.transaction.
		Model(&refreshToken).
		Where("id = ?", id).
		Update("used_at", gorm.Expr("now()")).
		Update("last_updated_ts", gorm.Expr("now()")).
		Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

func (w *UserRepositoryWrite) RevokeRefreshTokenByFamilyID(familyID string) error {
	var refreshToken model.RefreshToken
	if err := w.transaction.
		Model(&refreshToken).
		Where("family_id = ?", familyID).
		Update("revoked_at", gorm.Expr("now()")).
		Update("last_updated_ts", gorm.Expr("now()")).
		Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}

func (w *UserRepositoryWrite) RevokeRefreshTokenByUserID(userID uint) error {
	var refreshToken model.RefreshToken
	if err := w.transaction.
		Model(&refreshToken).
		Where("user_id = ?", userID).
		Update("revoked_at", gorm.Expr("now()")).
		Update("last_updated_ts", gorm.Expr("now()")).
		Error; err != nil {
		return helpers.Wrap(err)
	}
	return nil
}
