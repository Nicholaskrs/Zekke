package fixture

import (
	"testing"

	"gorm.io/gorm"

	"template-go/data/model"
	permissionRepo "template-go/modules/permission/repository"
	permissionSvc "template-go/modules/permission/svc"
)

type PermissionFixture struct {
	db      *gorm.DB
	Service permissionSvc.PermissionAdminService
	Query   *PermissionQuery
}

func NewPermissionFixture(t *testing.T) *PermissionFixture {
	t.Helper()
	db, _ := NewTestDatabase(t)
	fixture := &PermissionFixture{db: db, Query: NewPermissionQuery(t, db)}
	fixture.Service = fixture.NewService()
	return fixture
}

func (p *PermissionFixture) NewService() permissionSvc.PermissionAdminService {
	return permissionSvc.NewPermissionAdminService(*permissionRepo.NewPermissionStorage(p.db))
}

type PrivilegeGroupRow struct {
	Code        string
	Description string
}

func (p *PermissionFixture) SeedPrivilegeGroup(t *testing.T, row PrivilegeGroupRow) *model.PrivilegeGroup {
	t.Helper()
	group := &model.PrivilegeGroup{
		Code:        row.Code,
		Description: row.Description,
	}
	mustCreate(t, p.db, group, "privilege group")
	return group
}

func (p *PermissionFixture) SeedPrivilegeGroups(t *testing.T, rows []PrivilegeGroupRow) []*model.PrivilegeGroup {
	t.Helper()
	groups := make([]*model.PrivilegeGroup, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, p.SeedPrivilegeGroup(t, row))
	}
	return groups
}

type PrivilegeGroupPrivilegeRow struct {
	PrivilegeGroupCode string
	Privilege          string
}

func (p *PermissionFixture) SeedPrivilegeGroupPrivilege(t *testing.T, row PrivilegeGroupPrivilegeRow) *model.PrivilegeGroupPrivilege {
	t.Helper()
	link := &model.PrivilegeGroupPrivilege{
		PrivilegeGroupCode: row.PrivilegeGroupCode,
		Privilege:          row.Privilege,
	}
	mustCreate(t, p.db, link, "privilege group privilege")
	return link
}

func (p *PermissionFixture) SeedPrivilegeGroupPrivileges(t *testing.T, rows []PrivilegeGroupPrivilegeRow) []*model.PrivilegeGroupPrivilege {
	t.Helper()
	privileges := make([]*model.PrivilegeGroupPrivilege, 0, len(rows))
	for _, row := range rows {
		privileges = append(privileges, p.SeedPrivilegeGroupPrivilege(t, row))
	}
	return privileges
}

func (p *PermissionFixture) SeedUserPrivilegeGroup(t *testing.T, userID uint, group string) *model.UserPrivilegeGroup {
	t.Helper()
	userGroup := &model.UserPrivilegeGroup{
		UserID:             userID,
		PrivilegeGroupCode: group,
	}
	mustCreate(t, p.db, userGroup, "user privilege group")
	return userGroup
}

// SeedPrivilege creates a privilege that can be assigned to groups.
func (p *PermissionFixture) SeedPrivilege(t *testing.T, code string) *model.Privilege {
	t.Helper()
	privilege := &model.Privilege{Privilege: code}
	mustCreate(t, p.db, privilege, "privilege")
	return privilege
}
