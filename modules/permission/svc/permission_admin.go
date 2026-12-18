package svc

import (
	"context"
	"net/http"
	"sync"
	"template-go/base/dto"
	"template-go/base/helpers"
	"template-go/core/telemetry/logger"
	"template-go/data/model"
	permissionConst "template-go/modules/permission/permission"
	permission "template-go/modules/permission/repository"
	"time"
)

type PermissionAdminServiceImpl struct {
	Repository permission.PermissionStorage
	Logger     logger.Logger

	// The privilege cache maps privilege group -> privilege -> granted. It is
	// invalidated in this process when privileges change, and expires after
	// privilegeCacheTTL so other replicas pick up changes too.
	mu              sync.RWMutex
	cache           map[string]map[string]bool
	cacheLoadedAt   time.Time
	cacheGeneration uint64
}

// privilegeCacheTTL bounds how long another replica can serve privileges that were
// changed elsewhere.
const privilegeCacheTTL = time.Minute

func NewPermissionAdminService(
	repository permission.PermissionStorage,
) PermissionAdminService {
	return &PermissionAdminServiceImpl{
		Repository: repository,
		Logger:     logger.NewZerologLogger("PermissionAdminService"),
	}
}

func (i *PermissionAdminServiceImpl) ChangeAdminPrivilegeRole(ctx context.Context, paramIn *ChangeAdminPrivilegeRoleIn) *ChangeAdminPrivilegeRoleOut {
	resp := &ChangeAdminPrivilegeRoleOut{}
	if paramIn.UserAdminId == 0 {
		resp.ErrorMessage = "UserAdminId empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.TargetUserID == 0 {
		resp.ErrorMessage = "TargetUserID empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.NewPrivilegeGroup == "" {
		resp.ErrorMessage = "NewPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	repo := i.Repository.NewPermissionRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	isAllowed, err := i.hasPrivilege(repo.PermissionRepositoryRead, paramIn.AdminPrivilegeGroup, permissionConst.PVChangeAdminPrivilegeRole)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPrivilegeRole(): fail to get check permission")
		return resp
	}

	if isAllowed == false {
		resp.ErrorMessage = "User has no permission"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	exists, err := repo.CheckPrivilegeGroupExists(paramIn.NewPrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPrivilegeRole(): fail to check if privilege group exists")
		return resp
	}

	if exists == false {
		resp.ErrorMessage = "PrivilegeGroup doesn't exist"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	err = repo.UpsertUserPrivilegeGroup(&model.UserPrivilegeGroup{
		UserID:             uint(paramIn.TargetUserID),
		PrivilegeGroupCode: paramIn.NewPrivilegeGroup,
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPrivilegeRole(): fail to upsert user privilege group")
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPrivilegeRole(): fail to commit user privilege group")
		return resp
	}

	resp.Success = true

	return resp
}

func (i *PermissionAdminServiceImpl) InsertNewPrivilegeGroup(ctx context.Context, paramIn *InsertNewPrivilegeGroupIn) *InsertNewPrivilegeGroupOut {
	resp := &InsertNewPrivilegeGroupOut{}
	if paramIn.UserAdminId == 0 {
		resp.ErrorMessage = "UserAdminId empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.PrivilegeGroup == "" {
		resp.ErrorMessage = "NewPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	repo := i.Repository.NewPermissionRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	isAllowed, err := i.hasPrivilege(repo.PermissionRepositoryRead, paramIn.AdminPrivilegeGroup, permissionConst.PVInsertPrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "InsertNewPrivilegeGroup(): fail to get check permission")
		return resp
	}

	if isAllowed == false {
		resp.ErrorMessage = "User has no permission"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	exists, err := repo.CheckPrivilegeGroupExists(paramIn.PrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "InsertNewPrivilegeGroup(): fail to check if privilege group exists")
		return resp
	}
	if exists == true {
		resp.ErrorMessage = "PrivilegeGroup already exists"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	err = repo.InsertPrivilegeGroup(&model.PrivilegeGroup{
		Code:        paramIn.PrivilegeGroup,
		Description: paramIn.Description,
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "InsertNewPrivilegeGroup(): fail to insert privilege group")
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "InsertNewPrivilegeGroup(): fail to commit")
		return resp
	}
	resp.Success = true

	return resp
}

func (i *PermissionAdminServiceImpl) AssignPrivilegeToGroup(ctx context.Context, paramIn *AssignPrivilegeToGroupIn) *AssignPrivilegeToGroupOut {
	resp := &AssignPrivilegeToGroupOut{}

	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.UserAdminId == 0 {
		resp.ErrorMessage = "UserAdminId empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.PrivilegeCode == "" {
		resp.ErrorMessage = "PrivilegeCode empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.TargetPrivilegeGroup == "" {
		resp.ErrorMessage = "TargetPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	repo := i.Repository.NewPermissionRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	allowed, err := i.hasPrivilege(repo.PermissionRepositoryRead, paramIn.AdminPrivilegeGroup, permissionConst.PVAssignPrivilegeToGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "AssignPrivilegeToGroup(): fail to get check permission")
		return resp
	}
	if allowed == false {
		resp.ErrorMessage = "Admin has no permission"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	exists, err := repo.CheckPrivilegeGroupExists(paramIn.TargetPrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "AssignPrivilegeToGroup(): fail to check if privilege group exist")
		return resp
	}

	if exists == false {
		resp.ErrorMessage = "PrivilegeGroup doesn't exist"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	privilegeExists, err := repo.CheckPrivilegeExists(paramIn.PrivilegeCode)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "AssignPrivilegeToGroup(): fail to check if privilege exists")
		return resp
	}
	if privilegeExists == false {
		resp.ErrorMessage = "Privilege doesn't exist"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	alreadyAssigned, err := repo.CheckPrivilegeGroupPrivilegeExists(paramIn.TargetPrivilegeGroup, paramIn.PrivilegeCode)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "AssignPrivilegeToGroup(): fail to check existing assignment")
		return resp
	}
	if alreadyAssigned == true {
		resp.ErrorMessage = "Privilege is already assigned to the group"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	err = repo.AssignPrivilegeToPrivilegeGroup(&model.PrivilegeGroupPrivilege{
		PrivilegeGroupCode: paramIn.TargetPrivilegeGroup,
		Privilege:          paramIn.PrivilegeCode,
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "AssignPrivilegeToGroup(): fail to assign privilege group")
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "AssignPrivilegeToGroup(): fail to commit")
		return resp
	}

	// Invalidate before returning, so the caller's next request sees the change.
	i.clearPrivilegeCache()

	resp.Success = true
	return resp
}

func (i *PermissionAdminServiceImpl) HasPrivilege(ctx context.Context, paramIn *HasPrivilegeIn) *HasPrivilegeOut {
	resp := &HasPrivilegeOut{}

	if paramIn.PrivilegeGroup == "" {
		resp.ErrorMessage = "PrivilegeGroup Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Privilege == "" {
		resp.ErrorMessage = "Privilege Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	permissionReadRepo := i.Repository.NewPermissionRepositoryRead(ctx)

	isAllowed, err := i.hasPrivilege(permissionReadRepo, paramIn.PrivilegeGroup, paramIn.Privilege)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "HasPrivilege(): fail to get permission map")
		return resp
	}
	resp.IsAllowed = isAllowed
	resp.Success = true
	return resp
}

// GetAdminGroupPrivilege has no privilege group check because it's used to get user's permission group.
func (i *PermissionAdminServiceImpl) GetAdminGroupPrivilege(ctx context.Context, paramIn *GetAdminGroupPrivilegeIn) *GetAdminGroupPrivilegeOut {
	resp := &GetAdminGroupPrivilegeOut{}

	if paramIn.UserAdminId == 0 {
		resp.ErrorMessage = "UserAdminId Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	permissionRepo := i.Repository.NewPermissionRepositoryRead(ctx)

	userPrivilegeGroup, err := permissionRepo.GetUserPrivilegeGroup(paramIn.UserAdminId)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "GetAdminGroupPrivilege(): failed to get admin group privileges")
		return resp
	}

	resp.Success = true
	resp.AdminPrivilegeGroup = userPrivilegeGroup
	return resp
}

func (i *PermissionAdminServiceImpl) CheckAdminGroupPrivilegeExists(ctx context.Context, paramIn *CheckAdminGroupPrivilegeExistsIn) *CheckAdminGroupPrivilegeExistsOut {
	resp := &CheckAdminGroupPrivilegeExistsOut{}

	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.PrivilegeGroup == "" {
		resp.ErrorMessage = "PrivilegeGroup Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	permissionRepo := i.Repository.NewPermissionRepositoryRead(ctx)

	isAllowed, err := i.hasPrivilege(permissionRepo, paramIn.AdminPrivilegeGroup, permissionConst.PVCheckAdminGroupPrivilegeExists)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "CheckAdminGroupPrivilegeExists(): fail to get check permission")
		return resp
	}

	if isAllowed == false {
		resp.ErrorMessage = "User has no permission"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	isExists, err := permissionRepo.CheckPrivilegeGroupExists(paramIn.PrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "CheckAdminGroupPrivilegeExists(): failed to get check group privileges")
		return resp
	}

	resp.Success = true
	resp.IsExists = isExists
	return resp
}

func (i *PermissionAdminServiceImpl) FilterPrivilegeGroup(ctx context.Context, paramIn *FilterPrivilegeGroupIn) *FilterPrivilegeGroupOut {
	resp := &FilterPrivilegeGroupOut{}

	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.AdminUserId == 0 {
		resp.ErrorMessage = "AdminUserId Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Page <= 0 {
		resp.ErrorMessage = "Page Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Limit <= 0 {
		resp.ErrorMessage = "Limit Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	permissionRepo := i.Repository.NewPermissionRepositoryRead(ctx)

	isAllowed, err := i.hasPrivilege(permissionRepo, paramIn.AdminPrivilegeGroup, permissionConst.PVFilterPrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterPrivilegeGroup(): fail to get check permission")
		return resp
	}

	if isAllowed == false {
		resp.ErrorMessage = "User has no permission"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	filter := permission.FilterPrivilegeGroup{
		PaginateIn: dto.PaginateIn{
			Limit: paramIn.Limit,
			Page:  paramIn.Page,
		},
	}

	privilegeGroups, err := permissionRepo.FilterPrivilegeGroup(filter)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterPrivilegeGroup(): failed to filter group")
		return resp
	}

	count, err := permissionRepo.FilterPrivilegeGroupCount(filter)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterPrivilegeGroup(): failed to count group filter")
		return resp
	}

	resp.Success = true
	resp.List = privilegeGroups
	resp.TotalRows = count
	return resp
}

// hasPrivilege reports whether the privilege is granted to the group.
// It reads from the cache and loads it with the given repo on a miss or after the TTL.
func (i *PermissionAdminServiceImpl) hasPrivilege(repo *permission.PermissionRepositoryRead, group, privilege string) (bool, error) {
	// Fast path: read from the cache.
	i.mu.RLock()
	if i.cache != nil && time.Since(i.cacheLoadedAt) < privilegeCacheTTL {
		allowed := i.cache[group][privilege]
		i.mu.RUnlock()
		return allowed, nil
	}
	generation := i.cacheGeneration
	i.mu.RUnlock()

	// Cache miss: load from the repository.
	privileges, err := repo.GetPrivilegeGroupPrivileges()
	if err != nil {
		return false, err
	}

	i.mu.Lock()
	defer i.mu.Unlock()
	// Publish only if the cache was not invalidated while loading. Otherwise this load
	// may have read the data from before the change and would bring the stale data back.
	if i.cacheGeneration == generation {
		i.cache = privileges
		i.cacheLoadedAt = time.Now()
	}
	return privileges[group][privilege], nil
}

// clearPrivilegeCache invalidates the privilege cache. The next call to hasPrivilege
// reloads the data from the database, and loads already in flight are discarded.
func (i *PermissionAdminServiceImpl) clearPrivilegeCache() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.cache = nil
	i.cacheGeneration++
}

func (i *PermissionAdminServiceImpl) FilterPrivilegeGroupPrivileges(
	ctx context.Context,
	paramIn *FilterPrivilegeGroupPrivilegesIn,
) *FilterPrivilegeGroupPrivilegesOut {
	resp := &FilterPrivilegeGroupPrivilegesOut{}

	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.AdminUserId == 0 {
		resp.ErrorMessage = "AdminUserId Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.PrivilegeGroup == "" {
		resp.ErrorMessage = "PrivilegeGroup Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Page <= 0 {
		resp.ErrorMessage = "Page Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Limit <= 0 {
		resp.ErrorMessage = "Limit Empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	permissionRepo := i.Repository.NewPermissionRepositoryRead(ctx)

	isAllowed, err := i.hasPrivilege(permissionRepo, paramIn.AdminPrivilegeGroup, permissionConst.PVFilterPrivilege)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterPrivilege(): fail to get check permission")
		return resp
	}

	if isAllowed == false {
		resp.ErrorMessage = "User has no permission"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	filter := permission.FilterPrivilegeGroupPrivilege{
		PaginateIn: dto.PaginateIn{
			Limit: paramIn.Limit,
			Page:  paramIn.Page,
		},
		PrivilegeGroup: paramIn.PrivilegeGroup,
	}

	privilegeGroups, err := permissionRepo.FilterPrivilegeGroupPrivilege(filter)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterPrivilege(): failed to filter privilege")
		return resp
	}

	count, err := permissionRepo.FilterPrivilegeGroupPrivilegeCount(filter)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterPrivilege(): failed to count filter")
		return resp
	}

	resp.Success = true
	resp.List = privilegeGroups
	resp.TotalRows = count
	return resp
}
