package fixture

import (
	"testing"

	"gorm.io/gorm"

	"template-go/data/model"
)

type UserQuery struct {
	t  *testing.T
	db *gorm.DB
}

func NewUserQuery(t *testing.T, db *gorm.DB) *UserQuery {
	return &UserQuery{
		t:  t,
		db: db,
	}
}

func (q *UserQuery) FindAll() []model.User {
	var users []model.User
	if err := q.db.Find(&users).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return users
}

func (q *UserQuery) FindByID(id uint) *model.User {
	var user model.User
	if err := q.db.First(&user, id).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return &user
}

func (q *UserQuery) CountUsers() int64 {
	var count int64
	if err := q.db.Model(&model.User{}).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *UserQuery) CountActiveUsers() int64 {
	var count int64
	if err := q.db.Model(&model.User{}).Where("deleted_at is null").Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *UserQuery) FindRefreshTokensByUserID(userID uint) []model.RefreshToken {
	var tokens []model.RefreshToken
	if err := q.db.Where("user_id = ?", userID).Order("id").Find(&tokens).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return tokens
}

func (q *UserQuery) CountRefreshTokens() int64 {
	var count int64
	if err := q.db.Model(&model.RefreshToken{}).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *UserQuery) FindFcmTokensByUserID(userID uint) []model.FcmToken {
	var tokens []model.FcmToken
	if err := q.db.Where("user_id = ?", userID).Order("id").Find(&tokens).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return tokens
}

func (q *UserQuery) CountFcmTokens() int64 {
	var count int64
	if err := q.db.Model(&model.FcmToken{}).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *UserQuery) FindByUsername(username string) *model.User {
	var user model.User
	if err := q.db.Where("username = ?", username).First(&user).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return &user
}

// GetAllUsers returns every user row, soft deleted ones included, by ID.
func (q *UserQuery) GetAllUsers() map[uint]model.User {
	var rows []model.User
	if err := q.db.Find(&rows).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make(map[uint]model.User, len(rows))
	for _, r := range rows {
		result[r.ID] = r
	}
	return result
}

// GetAllRoles returns every role row by code.
func (q *UserQuery) GetAllRoles() map[string]model.Role {
	var rows []model.Role
	if err := q.db.Find(&rows).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make(map[string]model.Role, len(rows))
	for _, r := range rows {
		result[r.Code] = r
	}
	return result
}

// GetAllRefreshTokens returns every refresh token row by ID.
func (q *UserQuery) GetAllRefreshTokens() map[uint]model.RefreshToken {
	var rows []model.RefreshToken
	if err := q.db.Find(&rows).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make(map[uint]model.RefreshToken, len(rows))
	for _, r := range rows {
		result[r.ID] = r
	}
	return result
}

// GetAllFcmTokens returns every FCM token row by ID.
func (q *UserQuery) GetAllFcmTokens() map[uint]model.FcmToken {
	var rows []model.FcmToken
	if err := q.db.Find(&rows).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make(map[uint]model.FcmToken, len(rows))
	for _, r := range rows {
		result[r.ID] = r
	}
	return result
}
