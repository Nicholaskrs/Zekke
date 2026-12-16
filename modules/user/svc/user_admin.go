package svc

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/base/dto"
	"template-go/base/helpers"
	"template-go/core/telemetry/logger"
	"template-go/data/model"
	permissionSvc "template-go/modules/permission/svc"
	"template-go/modules/user/permission"
	userRepo "template-go/modules/user/repository"
	"template-go/util/config"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserAdminServiceImpl struct {
	UserStorage            userRepo.UserStorage
	PermissionAdminService permissionSvc.PermissionAdminService
	Config                 config.Config
	Logger                 logger.Logger
}

func NewUserAdminService(
	UserStorage userRepo.UserStorage,
	PermissionAdminService permissionSvc.PermissionAdminService,
	Config config.Config,
) UserAdminService {
	return &UserAdminServiceImpl{
		UserStorage:            UserStorage,
		PermissionAdminService: PermissionAdminService,
		Config:                 Config,
		Logger:                 logger.NewZerologLogger("UserAdminService"),
	}
}

func (i *UserAdminServiceImpl) LoginUserAdmin(ctx context.Context, paramIn *LoginUserAdminIn) *LoginUserAdminOut {
	resp := &LoginUserAdminOut{}
	repo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	// Find user based on its username
	user, err := repo.FindUserAdminByUsername(paramIn.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == false {
			helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUserAdmin(): failed to find user")
			return resp
		}
		// Take as long as a real password check, so timing does not reveal
		// whether the username exists.
		helpers.VerifyDummyPassword(paramIn.Password)
		resp.ErrorMessage = "invalid username or password"
		resp.ErrorCode = http.StatusUnauthorized
		return resp
	}

	// Validate password
	isVerified := helpers.VerifyPassword(paramIn.Password, user.Password)
	if isVerified == false {
		resp.ErrorMessage = "invalid username or password"
		resp.ErrorCode = http.StatusUnauthorized
		return resp
	}

	getAdminGroupPrivilegeResp := i.PermissionAdminService.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
		Trace:       paramIn.Trace,
		UserAdminId: int(user.ID),
	})
	if getAdminGroupPrivilegeResp.Success == false {
		i.Logger.Error(paramIn.Trace).Msg("LoginUserAdmin(): get admin privilege failed")
		resp.ErrorMessage = getAdminGroupPrivilegeResp.ErrorMessage
		resp.ErrorCode = getAdminGroupPrivilegeResp.ErrorCode
		return resp
	}
	if getAdminGroupPrivilegeResp.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "admin has no privilege group"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	// Generate token.
	token, err := i.generateToken(user.ID, user.Email, user.FullName, getAdminGroupPrivilegeResp.AdminPrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUserAdmin(): failed to create token")
		return resp
	}

	refreshToken, err := helpers.RandomToken()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUserAdmin(): failed to create random token")
		return resp
	}

	now := helpers.TimeNow()
	expire := now.Add(constants.RefreshTTL)

	err = repo.InsertRefreshToken(&model.RefreshToken{
		UserID:    user.ID,
		FamilyID:  uuid.NewString(),
		TokenHash: helpers.HashToken(refreshToken),
		ExpireAt:  &expire,
		Timestamp: &model.Timestamp{
			CreatedTs:     now,
			LastUpdatedTs: now,
		},
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUserAdmin(): failed to insert refresh token")
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUserAdmin(): failed to commit")
		return resp
	}

	resp.Success = true
	resp.Token = token
	resp.UserID = user.ID
	resp.AdminGroupPrivilege = getAdminGroupPrivilegeResp.AdminPrivilegeGroup
	resp.FullName = user.FullName
	resp.Username = user.Username
	resp.ExpireIn = int(constants.AccessTTL.Seconds())
	resp.RefreshToken = refreshToken
	return resp
}

// generateToken used to generate token that used in Login. It sets claims filled with user's id, email, name, and privilege group.
func (i *UserAdminServiceImpl) generateToken(id uint, email string, name string, privilegeGroup string) (string, error) {
	claims := &auth.AdminClaims{
		AdminID:          id,
		Email:            email,
		FullName:         name,
		PrivilegeGroup:   privilegeGroup,
		RegisteredClaims: auth.NewRegisteredClaims(i.Config.JwtIssuer, auth.AudienceAdmin, time.Now(), constants.AccessTTL),
	}

	tokenStr, err := auth.Sign(claims, i.Config.JwtSecret)
	if err != nil {
		return "", err
	}

	return tokenStr, nil
}

func (i *UserAdminServiceImpl) FilterUser(ctx context.Context, paramIn *AdminFilterUserIn) *AdminFilterUserOut {
	resp := &AdminFilterUserOut{}

	hasPrivilegeOut := i.PermissionAdminService.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
		Trace:          paramIn.Trace,
		PrivilegeGroup: paramIn.AdminPrivilegeGroup,
		Privilege:      permission.PVFilterUser,
	})

	if hasPrivilegeOut.Success == false {
		i.Logger.Error(paramIn.Trace).Msg("FilterUser(): failed to check user privilege")
		resp.ErrorMessage = hasPrivilegeOut.ErrorMessage
		resp.ErrorCode = hasPrivilegeOut.ErrorCode
		return resp
	}

	if hasPrivilegeOut.IsAllowed == false {
		resp.ErrorMessage = "User has no privilege"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	repo := i.UserStorage.NewUserRepositoryRead(ctx)

	filterUser := userRepo.FilterUser{
		PaginateIn: dto.PaginateIn{
			Limit: paramIn.Limit,
			Page:  paramIn.Page,
		},
		IsDeleted: false,
	}

	users, err := repo.FilterUser(filterUser)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterUser(): failed to filter user")
		return resp
	}

	totalRows, err := repo.FilterUserCount(filterUser)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "FilterUser(): failed to filter user count")
		return resp
	}

	resp.Success = true
	resp.Users = users
	resp.TotalRows = totalRows
	return resp
}

func (i *UserAdminServiceImpl) DeleteUser(ctx context.Context, paramIn *AdminDeleteUserIn) *AdminDeleteUserOut {
	resp := &AdminDeleteUserOut{}

	if paramIn.UserId <= 0 {
		resp.ErrorMessage = "UserId empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}
	if paramIn.AdminPrivilegeGroup == "" {
		resp.ErrorMessage = "AdminPrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.AdminUserId <= 0 {
		resp.ErrorMessage = "AdminUserId empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	hasPrivilegeOut := i.PermissionAdminService.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
		Trace:          paramIn.Trace,
		PrivilegeGroup: paramIn.AdminPrivilegeGroup,
		Privilege:      permission.PVDeleteUser,
	})
	if hasPrivilegeOut.Success == false {
		resp.ErrorMessage = hasPrivilegeOut.ErrorMessage
		resp.ErrorCode = hasPrivilegeOut.ErrorCode
		return resp
	}
	if hasPrivilegeOut.IsAllowed == false {
		resp.ErrorMessage = "User has no privilege"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	if paramIn.UserId == paramIn.AdminUserId {
		resp.ErrorMessage = "cannot delete your own account"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	groupOut := i.PermissionAdminService.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
		Trace:       paramIn.Trace,
		UserAdminId: paramIn.UserId,
	})
	if groupOut.Success == false {
		resp.ErrorMessage = groupOut.ErrorMessage
		resp.ErrorCode = groupOut.ErrorCode
		return resp
	}
	targetGroup := groupOut.AdminPrivilegeGroup
	if targetGroup == constants.SuperUserPrivilegeGroup {
		resp.ErrorMessage = "cannot delete a SuperUser administrator"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	repo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	if err := repo.DeleteUserByID(uint(paramIn.UserId)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == true {
			resp.ErrorMessage = "user not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "DeleteUser(): failed to delete user")
		return resp
	}

	if err := repo.Commit(ctx); err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "DeleteUser(): failed to commit")
		return resp
	}

	resp.Success = true
	return resp
}

func (i *UserAdminServiceImpl) Refresh(ctx context.Context, paramIn *AdminRefreshIn) *AdminRefreshOut {
	resp := &AdminRefreshOut{}
	h := helpers.HashToken(paramIn.RefreshToken)

	// Atomic: only one request can consume a given refresh token.
	repo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	refreshToken, err := repo.LockRefreshToken(h)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == true {
			resp.ErrorMessage = "Refresh token not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to lock refresh token")
		return resp
	}
	now := helpers.TimeNow()

	if refreshToken.ExpireAt.Before(now) == true || refreshToken.RevokedAt != nil {
		resp.ErrorMessage = "Token is expired"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	if refreshToken.UsedAt != nil {
		// Token is reused possibly stolen revoke everything that generated by this familyID.
		err = repo.RevokeRefreshTokenByFamilyID(refreshToken.FamilyID)
		if err != nil {
			helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to revoke refresh token")
			return resp
		}
		if err = repo.Commit(ctx); err != nil {
			helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to commit token revocation")
			return resp
		}

		resp.ErrorMessage = "Token is already used"
		resp.ErrorCode = http.StatusForbidden
		return resp

	}

	// Only an active admin can refresh here; user refresh tokens live in the same table.
	user, err := repo.FindUserByID(refreshToken.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == true {
			resp.ErrorMessage = "Refresh token not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to get user")
		return resp
	}
	if user.Role != constants.RoleAdmin {
		resp.ErrorMessage = "Refresh token not found"
		resp.ErrorCode = http.StatusNotFound
		return resp
	}

	err = repo.UseRefreshToken(int(refreshToken.ID))
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to use refresh token")
		return resp
	}

	groupOut := i.PermissionAdminService.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
		Trace:       paramIn.Trace,
		UserAdminId: int(user.ID),
	})
	if groupOut.Success == false {
		resp.ErrorMessage = groupOut.ErrorMessage
		resp.ErrorCode = groupOut.ErrorCode
		return resp
	}
	privilegeGroup := groupOut.AdminPrivilegeGroup

	token, err := i.generateToken(user.ID, user.Email, user.FullName, privilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to create token")
		return resp
	}

	expire := now.Add(constants.RefreshTTL)
	newRefreshToken, err := helpers.RandomToken()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to generate random token")
		return resp
	}

	err = repo.InsertRefreshToken(&model.RefreshToken{
		UserID:    user.ID,
		FamilyID:  refreshToken.FamilyID,
		TokenHash: helpers.HashToken(newRefreshToken),
		ExpireAt:  &expire,
		Timestamp: &model.Timestamp{
			CreatedTs:     now,
			LastUpdatedTs: now,
		},
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to insert refresh token")
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to commit")
		return resp
	}

	resp.Success = true
	resp.RefreshToken = newRefreshToken
	resp.AccessToken = token
	resp.ExpireIn = int(constants.AccessTTL.Seconds())
	return resp
}

func (i *UserAdminServiceImpl) ChangeAdminPassword(ctx context.Context, paramIn *AdminChangePasswordIn) *AdminChangePasswordOut {
	resp := &AdminChangePasswordOut{}

	if paramIn.UserAdminId == 0 {
		resp.ErrorMessage = "UserAdminId empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.NewPassword == "" {
		resp.ErrorMessage = "NewPassword empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.OldPassword == "" {
		resp.ErrorMessage = "OldPassword empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if msg := helpers.ValidatePassword(paramIn.NewPassword); msg != "" {
		resp.ErrorMessage = msg
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.NewPassword == paramIn.OldPassword {
		resp.ErrorMessage = "new password must differ from the old password"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	repo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	user, err := repo.FindUserByID(uint(paramIn.UserAdminId))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == true {
			resp.ErrorMessage = "User not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}

		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): find user id fail")
		return resp
	}

	// Validate password
	isVerified := helpers.VerifyPassword(paramIn.OldPassword, user.Password)
	if isVerified == false {
		resp.ErrorMessage = "invalid old password"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	user.Password, err = helpers.HashPassword(paramIn.NewPassword)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): hash password failed")
		return resp
	}

	err = repo.UpdateUser(user)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): update user failed")
		return resp
	}

	getAdminGroupPrivilegeResp := i.PermissionAdminService.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
		Trace:       paramIn.Trace,
		UserAdminId: int(user.ID),
	})
	if getAdminGroupPrivilegeResp.Success == false {
		i.Logger.Error(paramIn.Trace).Msg("ChangeAdminPassword(): get admin privilege failed")
		resp.ErrorMessage = getAdminGroupPrivilegeResp.ErrorMessage
		resp.ErrorCode = getAdminGroupPrivilegeResp.ErrorCode
		return resp
	}

	// Token is reused possibly stolen revoke everything that generated by this familyID.
	err = repo.RevokeRefreshTokenByUserID(uint(paramIn.UserAdminId))
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): failed to revoke refresh token by user id")
		return resp
	}

	accessToken, err := i.generateToken(user.ID, user.Email, user.FullName, getAdminGroupPrivilegeResp.AdminPrivilegeGroup)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): failed to create token")
		return resp
	}

	refreshToken, err := helpers.RandomToken()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): failed to create random token")
		return resp
	}

	now := helpers.TimeNow()
	expire := now.Add(constants.RefreshTTL)

	err = repo.InsertRefreshToken(&model.RefreshToken{
		UserID:    user.ID,
		FamilyID:  uuid.NewString(),
		TokenHash: helpers.HashToken(refreshToken),
		ExpireAt:  &expire,
		Timestamp: &model.Timestamp{
			CreatedTs:     now,
			LastUpdatedTs: now,
		},
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): failed to insert refresh token")
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "ChangeAdminPassword(): failed to commit")
		return resp
	}

	resp.Success = true
	resp.AccessToken = accessToken
	resp.RefreshToken = refreshToken
	resp.ExpireIn = int(constants.AccessTTL.Seconds())
	return resp
}

func (i *UserAdminServiceImpl) RegisterNewAdmin(ctx context.Context, paramIn *RegisterNewAdminIn) *RegisterNewAdminOut {
	resp := &RegisterNewAdminOut{}

	paramIn.Email = strings.TrimSpace(paramIn.Email)
	paramIn.Username = strings.TrimSpace(paramIn.Username)
	paramIn.PrivilegeGroup = strings.TrimSpace(paramIn.PrivilegeGroup)
	paramIn.FullName = strings.TrimSpace(paramIn.FullName)
	paramIn.AdminPrivilegeGroup = strings.TrimSpace(paramIn.AdminPrivilegeGroup)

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

	if paramIn.Username == "" {
		resp.ErrorMessage = "Username empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Password == "" {
		resp.ErrorMessage = "Password empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if msg := helpers.ValidatePassword(paramIn.Password); msg != "" {
		resp.ErrorMessage = msg
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.Email == "" {
		resp.ErrorMessage = "Email empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.FullName == "" {
		resp.ErrorMessage = "FullName empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	if paramIn.PrivilegeGroup == "" {
		resp.ErrorMessage = "PrivilegeGroup empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	getAdminGroupPrivilegeResp := i.PermissionAdminService.CheckAdminGroupPrivilegeExists(ctx, &permissionSvc.CheckAdminGroupPrivilegeExistsIn{
		Trace:               paramIn.Trace,
		AdminPrivilegeGroup: paramIn.AdminPrivilegeGroup,
		PrivilegeGroup:      paramIn.PrivilegeGroup,
	})
	if getAdminGroupPrivilegeResp.Success == false {
		i.Logger.Error(paramIn.Trace).Msg("RegisterNewAdmin(): get admin privilege failed")
		resp.ErrorMessage = getAdminGroupPrivilegeResp.ErrorMessage
		resp.ErrorCode = getAdminGroupPrivilegeResp.ErrorCode
		return resp
	}
	if getAdminGroupPrivilegeResp.IsExists == false {
		resp.ErrorMessage = "PrivilegeGroup doesn't exists"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	hasPrivilegeOut := i.PermissionAdminService.HasPrivilege(ctx, &permissionSvc.HasPrivilegeIn{
		Trace:          paramIn.Trace,
		PrivilegeGroup: paramIn.AdminPrivilegeGroup,
		Privilege:      permission.PVRegisterAdminUser,
	})
	if hasPrivilegeOut.Success == false {
		i.Logger.Error(paramIn.Trace).Msg("RegisterNewAdmin(): check admin privilege failed")
		resp.ErrorMessage = hasPrivilegeOut.ErrorMessage
		resp.ErrorCode = hasPrivilegeOut.ErrorCode
		return resp
	}
	if hasPrivilegeOut.IsAllowed == false {
		resp.ErrorMessage = "User has no privilege"
		resp.ErrorCode = http.StatusForbidden
		return resp
	}

	repo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	passwordHash, err := helpers.HashPassword(paramIn.Password)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "RegisterNewAdmin(): hash password failed")
		return resp
	}

	now := helpers.TimeNow()

	isExists, err := repo.CheckUsernameExists(paramIn.Username)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "RegisterNewAdmin(): check username failed")
		return resp
	}
	if isExists == true {
		resp.ErrorMessage = "Username is already exists"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	isExists, err = repo.CheckEmailExists(paramIn.Email)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "RegisterNewAdmin(): check email failed")
		return resp
	}
	if isExists == true {
		resp.ErrorMessage = "Email is already exists"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	newAdminId, err := repo.CreateUser(&model.User{
		ID:         0,
		ExternalID: uuid.New().String(),
		Username:   strings.ToLower(paramIn.Username),
		Email:      strings.ToLower(paramIn.Email),
		Password:   passwordHash,
		FullName:   paramIn.FullName,
		Role:       constants.RoleAdmin,
		Timestamp: &model.Timestamp{
			CreatedTs:     now,
			LastUpdatedTs: now,
		},
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "RegisterNewAdmin(): insert user failed")
		return resp
	}

	// The permission module owns the group assignment (and checks the caller may
	// assign groups). The user is committed only if the assignment succeeds.
	assignOut := i.PermissionAdminService.ChangeAdminPrivilegeRole(ctx, &permissionSvc.ChangeAdminPrivilegeRoleIn{
		Trace:               paramIn.Trace,
		UserAdminId:         paramIn.UserAdminId,
		AdminPrivilegeGroup: paramIn.AdminPrivilegeGroup,
		TargetUserID:        int(newAdminId),
		NewPrivilegeGroup:   paramIn.PrivilegeGroup,
	})
	if assignOut.Success == false {
		resp.ErrorMessage = assignOut.ErrorMessage
		resp.ErrorCode = assignOut.ErrorCode
		return resp
	}

	err = repo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "RegisterNewAdmin(): failed to commit")
		return resp
	}

	resp.Success = true
	resp.InsertedUserId = newAdminId
	return resp
}

func (i *UserAdminServiceImpl) GetActiveAdminSession(ctx context.Context, paramIn *GetActiveAdminSessionIn) *GetActiveAdminSessionOut {
	resp := &GetActiveAdminSessionOut{}
	if paramIn.UserAdminId <= 0 {
		resp.Success = true
		return resp
	}

	repo := i.UserStorage.NewUserRepositoryRead(ctx)

	user, err := repo.FindUserByID(uint(paramIn.UserAdminId))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) == true {
			// Deleted or unknown account: not active.
			resp.Success = true
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "GetActiveAdminSession(): find user failed")
		return resp
	}
	if user.Role != constants.RoleAdmin {
		resp.Success = true
		return resp
	}

	groupOut := i.PermissionAdminService.GetAdminGroupPrivilege(ctx, &permissionSvc.GetAdminGroupPrivilegeIn{
		Trace:       paramIn.Trace,
		UserAdminId: int(user.ID),
	})
	if groupOut.Success == false {
		resp.ErrorMessage = groupOut.ErrorMessage
		resp.ErrorCode = groupOut.ErrorCode
		return resp
	}
	privilegeGroup := groupOut.AdminPrivilegeGroup

	resp.Success = true
	// An admin without a privilege group can do nothing, so treat them as inactive.
	resp.IsActive = privilegeGroup != ""
	resp.PrivilegeGroup = privilegeGroup
	return resp
}
