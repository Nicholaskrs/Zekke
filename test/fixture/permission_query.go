package fixture

import (
	"testing"

	"gorm.io/gorm"

	"template-go/data/model"
)

type PermissionQuery struct {
	t  *testing.T
	db *gorm.DB
}

func NewPermissionQuery(t *testing.T, db *gorm.DB) *PermissionQuery {
	return &PermissionQuery{t: t, db: db}
}

func (q *PermissionQuery) FindPrivilegeGroupByCode(code string) *model.PrivilegeGroup {
	q.t.Helper()
	var group model.PrivilegeGroup
	if err := q.db.Where("code = ?", code).Order("id").First(&group).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return &group
}

func (q *PermissionQuery) CountPrivilegeGroups() int64 {
	q.t.Helper()
	var count int64
	if err := q.db.Model(&model.PrivilegeGroup{}).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *PermissionQuery) GetAllPrivilegeGroup() map[string]string {
	q.t.Helper()

	var groups []*model.PrivilegeGroup
	if err := q.db.Find(&groups).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make(map[string]string, len(groups))
	for _, g := range groups {
		result[g.Code] = g.Description
	}
	return result
}

func (q *PermissionQuery) CountPrivilegeGroupsByCode(code string) int64 {
	q.t.Helper()
	var count int64
	if err := q.db.Model(&model.PrivilegeGroup{}).Where("code = ?", code).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *PermissionQuery) FindUserPrivilegeGroup(userID uint) *model.UserPrivilegeGroup {
	q.t.Helper()
	var userGroup model.UserPrivilegeGroup
	if err := q.db.Where("user_id = ?", userID).First(&userGroup).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return &userGroup
}

func (q *PermissionQuery) GetAllUserPrivilegeGroup() map[uint]*model.UserPrivilegeGroup {
	q.t.Helper()

	var userGroups []*model.UserPrivilegeGroup
	if err := q.db.Find(&userGroups).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make(map[uint]*model.UserPrivilegeGroup, len(userGroups))
	for _, g := range userGroups {
		result[g.UserID] = g
	}
	return result
}

func (q *PermissionQuery) CountUserPrivilegeGroupsByUserID(userID uint) int64 {
	q.t.Helper()
	var count int64
	if err := q.db.Model(&model.UserPrivilegeGroup{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *PermissionQuery) FindPrivilegeGroupPrivileges(group string) []model.PrivilegeGroupPrivilege {
	q.t.Helper()
	var privileges []model.PrivilegeGroupPrivilege
	if err := q.db.Where("privilege_group_code = ?", group).Order("id").Find(&privileges).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	return privileges
}

// GetAllPrivilegeGroupPrivilege returns every "group|privilege" row, ordered so
// results compare cleanly even when the same pair is assigned more than once.
func (q *PermissionQuery) GetAllPrivilegeGroupPrivilege() []string {
	q.t.Helper()

	var rows []model.PrivilegeGroupPrivilege
	if err := q.db.Order("privilege_group_code, privilege, id").Find(&rows).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make([]string, 0, len(rows))
	for _, r := range rows {
		result = append(result, r.PrivilegeGroupCode+"|"+r.Privilege)
	}
	return result
}

func (q *PermissionQuery) CountPrivilegeGroupPrivileges() int64 {
	q.t.Helper()
	var count int64
	if err := q.db.Model(&model.PrivilegeGroupPrivilege{}).Count(&count).Error; err != nil {
		q.t.Fatal(err)
		return 0
	}
	return count
}

func (q *PermissionQuery) DeletePrivilegeGroupPrivilege(group, privilege string) {
	q.t.Helper()
	if err := q.db.Where("privilege_group_code = ? AND privilege = ?", group, privilege).
		Delete(&model.PrivilegeGroupPrivilege{}).Error; err != nil {
		q.t.Fatal(err)
	}
}

// GetAllPrivileges returns every privilege code, sorted.
func (q *PermissionQuery) GetAllPrivileges() []string {
	q.t.Helper()

	var rows []model.Privilege
	if err := q.db.Order("privilege, id").Find(&rows).Error; err != nil {
		q.t.Fatal(err)
		return nil
	}
	result := make([]string, 0, len(rows))
	for _, r := range rows {
		result = append(result, r.Privilege)
	}
	return result
}
