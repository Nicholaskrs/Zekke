package fixture

import (
	"template-go/data/model"
	"testing"

	"gorm.io/gorm"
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

// FindUserPrivilegeGroup returns the user's privilege group assignment, or nil.
func (q *UserQuery) FindUserPrivilegeGroup(userID uint) *model.UserPrivilegeGroup {
	var groups []model.UserPrivilegeGroup
	if err := q.db.Where("user_id = ?", userID).Find(&groups).Error; err != nil {
		q.t.Fatal(err)
	}
	if len(groups) == 0 {
		return nil
	}
	return &groups[0]
}

func (q *UserQuery) CountUserPrivilegeGroups() int64 {
	var count int64
	if err := q.db.Model(&model.UserPrivilegeGroup{}).Count(&count).Error; err != nil {
		q.t.Fatal(err)
	}
	return count
}
