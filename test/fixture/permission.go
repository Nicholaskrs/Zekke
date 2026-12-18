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

// UserPrivilegeGroupRow assigns a privilege group to a user. The user lives in
// the user module, so UserID is a plain number here.
type UserPrivilegeGroupRow struct {
	UserID             uint
	PrivilegeGroupCode string
}

// SeedUserPrivilegeGroup assigns one privilege group to a user.
func (p *PermissionFixture) SeedUserPrivilegeGroup(t *testing.T, row UserPrivilegeGroupRow) *model.UserPrivilegeGroup {
	t.Helper()
	userGroup := &model.UserPrivilegeGroup{
		UserID:             row.UserID,
		PrivilegeGroupCode: row.PrivilegeGroupCode,
	}
	mustCreate(t, p.db, userGroup, "user privilege group")
	return userGroup
}

// SeedUserPrivilegeGroups creates one assignment per row, in order, and returns
// them in the same order.
func (p *PermissionFixture) SeedUserPrivilegeGroups(t *testing.T, rows []UserPrivilegeGroupRow) []*model.UserPrivilegeGroup {
	t.Helper()
	userGroups := make([]*model.UserPrivilegeGroup, 0, len(rows))
	for _, row := range rows {
		userGroups = append(userGroups, p.SeedUserPrivilegeGroup(t, row))
	}
	return userGroups
}

// SeedPrivilege creates a privilege that can be assigned to groups.
func (p *PermissionFixture) SeedPrivilege(t *testing.T, code string) *model.Privilege {
	t.Helper()
	privilege := &model.Privilege{Privilege: code}
	mustCreate(t, p.db, privilege, "privilege")
	return privilege
}

// SeedPrivileges creates one privilege per code, in order, and returns them in
// the same order.
func (p *PermissionFixture) SeedPrivileges(t *testing.T, codes []string) []*model.Privilege {
	t.Helper()
	privileges := make([]*model.Privilege, 0, len(codes))
	for _, code := range codes {
		privileges = append(privileges, p.SeedPrivilege(t, code))
	}
	return privileges
}
