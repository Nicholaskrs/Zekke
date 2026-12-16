package svc

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/base/helpers"
	"template-go/core/telemetry/logger"
	"template-go/data/model"
	user "template-go/modules/user/repository"
	"template-go/util/config"

	"gorm.io/gorm"

	"github.com/google/uuid"
)

type UserServiceImpl struct {
	UserStorage user.UserStorage
	Config      config.Config
	Logger      logger.Logger
}

func NewUserService(
	UserStorage user.UserStorage,
	Config config.Config,
) UserService {
	return &UserServiceImpl{
		UserStorage: UserStorage,
		Config:      Config,
		Logger:      logger.NewZerologLogger("UserService"),
	}
}

func (i *UserServiceImpl) LoginUser(ctx context.Context, paramIn *LoginUserIn) *LoginUserOut {
	resp := &LoginUserOut{}
	userRepo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer userRepo.Rollback(ctx)

	// Find user based on its username
	usr, err := userRepo.FindUserByUsername(paramIn.Username)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUser(): failed to find user")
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
	isVerified := helpers.VerifyPassword(paramIn.Password, usr.Password)
	if !isVerified {
		resp.ErrorMessage = "invalid username or password"
		resp.ErrorCode = http.StatusUnauthorized
		return resp
	}

	// Generate token.
	token, err := i.generateToken(usr.ID, usr.Email, usr.FullName, usr.Role)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUser(): failed to create token")
		return resp
	}

	refreshToken, err := helpers.RandomToken()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUser(): failed to create random token")
		return resp
	}

	now, err := helpers.TimeNow()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): fail get current time")
		return resp
	}
	expire := now.Add(constants.RefreshTTL)

	err = userRepo.InsertRefreshToken(&model.RefreshToken{
		UserID:    usr.ID,
		FamilyID:  uuid.NewString(),
		TokenHash: helpers.HashToken(refreshToken),
		ExpireAt:  &expire,
		Timestamp: &model.Timestamp{
			CreatedTs:     now,
			LastUpdatedTs: now,
		},
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUser(): failed to insert refresh token")
		return resp
	}

	err = userRepo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "LoginUser(): failed to commit")
		return resp
	}

	resp.Success = true
	resp.Token = token
	resp.UserID = usr.ID
	resp.UserRole = usr.Role
	resp.FullName = usr.FullName
	resp.Username = usr.Username
	resp.RefreshToken = refreshToken
	return resp
}

// generateToken used to generate token that used in Login. It sets claims filled with user's id, email, name, and role.
func (i *UserServiceImpl) generateToken(id uint, email string, name string, role string) (string, error) {
	now, err := helpers.TimeNow()
	if err != nil {
		return "", helpers.Wrap(err)
	}
	claims := &auth.UserClaims{
		ID:               id,
		Email:            email,
		FullName:         name,
		Role:             role,
		RegisteredClaims: auth.NewRegisteredClaims(i.Config.JwtIssuer, auth.AudienceUser, now, constants.AccessTTL),
	}

	tokenStr, err := auth.Sign(claims, i.Config.JwtSecret)
	if err != nil {
		return "", helpers.Wrap(err)
	}
	return tokenStr, nil
}

func (i *UserServiceImpl) Register(ctx context.Context, paramIn *UserRegisterIn) *UserRegisterOut {
	resp := &UserRegisterOut{}

	// Usernames and emails are compared case-insensitively, so store them normalised.
	paramIn.Username = strings.ToLower(strings.TrimSpace(paramIn.Username))
	paramIn.Email = strings.ToLower(strings.TrimSpace(paramIn.Email))

	userRepo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer userRepo.Rollback(ctx)

	// Validate role
	isRoleExists, err := userRepo.CheckRoleExists(paramIn.UserRole)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): failed to check role exists")
		return resp
	}

	if !isRoleExists {
		i.Logger.Warn(paramIn.Trace).Msg("Register(): role not found")
		resp.ErrorMessage = "role not found"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	// Check if user already exists based on its username. If yes, return error indicating that the username cannot be duplicated.
	isUserExists, err := userRepo.CheckUserExistsByUsername(paramIn.Username)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): failed to check user by username")
		return resp
	}

	if isUserExists {
		resp.ErrorMessage = "username already exists"
		resp.ErrorCode = http.StatusUnprocessableEntity
		return resp
	}

	isEmailExists, err := userRepo.CheckEmailExists(paramIn.Email)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): failed to check user by email")
		return resp
	}

	if isEmailExists {
		resp.ErrorMessage = "email already exists"
		resp.ErrorCode = http.StatusUnprocessableEntity
		return resp
	}

	if msg := helpers.ValidatePassword(paramIn.Password); msg != "" {
		resp.ErrorMessage = msg
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	// Encrypt the password.
	hashedPassword, err := helpers.HashPassword(paramIn.Password)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): encrypt password failed")
		return resp
	}

	// Set user entity.
	now, err := helpers.TimeNow()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): fail get current time")
		return resp
	}

	var usr model.User
	usr.ExternalID = uuid.New().String()
	usr.Username = paramIn.Username
	usr.Email = paramIn.Email
	usr.Password = hashedPassword
	usr.FullName = paramIn.FullName
	usr.Role = paramIn.UserRole
	usr.Timestamp = &model.Timestamp{
		CreatedTs:     now,
		LastUpdatedTs: now,
	}

	_, err = userRepo.CreateUser(&usr)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): failed to create user")
		return resp
	}

	err = userRepo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Register(): commit failed")
		return resp
	}

	resp.Success = true
	return resp
}

func (i *UserServiceImpl) GetUser(ctx context.Context, paramIn *GetUserIn) *GetUserOut {
	resp := &GetUserOut{}
	userRepo := i.UserStorage.NewUserRepositoryRead(ctx)

	usr, err := userRepo.FindUserByID(paramIn.UserID)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.ErrorMessage = err.Error()
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "GetUser(): failed to FindUserByID")
		return resp
	}

	resp.Success = true
	resp.User = usr
	return resp
}

func (i *UserServiceImpl) InsertFcmToken(ctx context.Context, paramIn *InsertFcmTokenIn) *InsertFcmTokenOut {
	resp := &InsertFcmTokenOut{}
	userRepo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer userRepo.Rollback(ctx)

	// Check if user already exists based on its username. If yes, return error indicating that the username cannot be duplicated.
	usr, err := userRepo.FindUserByID(paramIn.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.ErrorMessage = err.Error()
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "CreateFcmToken(): failed to check userID exists")
		return resp
	}

	if usr == nil {
		resp.ErrorMessage = "user not found"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	// Set user entity.
	now, err := helpers.TimeNow()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "InsertFcmToken(): fail get current time")
		return resp
	}

	err = userRepo.CreateFcmToken(&model.FcmToken{
		UserID:   paramIn.UserID,
		FcmToken: paramIn.Token,
		Timestamp: &model.Timestamp{
			CreatedTs:     now,
			LastUpdatedTs: now,
		},
	})
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "CreateFcmToken(): failed to create fcmToken")
		return resp
	}

	err = userRepo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "CreateFcmToken(): commit failed")
		return resp
	}

	resp.Success = true
	return resp
}

func (i *UserServiceImpl) DeleteFcmTokenBulk(ctx context.Context, paramIn *DeleteFcmTokenBulkIn) *DeleteFcmTokenBulkOut {
	resp := &DeleteFcmTokenBulkOut{}
	if paramIn.UserID == 0 {
		resp.ErrorMessage = "UserID empty"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	userRepo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer userRepo.Rollback(ctx)

	err := userRepo.DeleteFcmTokenBulk(paramIn.UserID, paramIn.Tokens)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "DeleteFcmTokenBulk(): failed to create fcmToken")
		return resp

	}

	err = userRepo.Commit(ctx)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "DeleteFcmTokenBulk(): commit failed")
		return resp

	}

	resp.Success = true
	return resp
}

func (i *UserServiceImpl) GetUserFcmToken(ctx context.Context, paramIn *GetUserFcmTokenIn) *GetUserFcmTokenOut {
	resp := &GetUserFcmTokenOut{}
	userRepo := i.UserStorage.NewUserRepositoryRead(ctx)

	// Check if user already exists based on its username. If yes, return error indicating that the username cannot be duplicated.
	isUserExists, err := userRepo.FindUserByID(paramIn.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.ErrorCode = http.StatusNotFound
			resp.ErrorMessage = err.Error()
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "GetUserFcmToken(): failed to check userID exists")
		return resp

	}

	if isUserExists == nil {
		resp.ErrorMessage = "user not found"
		resp.ErrorCode = http.StatusBadRequest
		return resp
	}

	fcmTokens, err := userRepo.GetUserFcmToken(paramIn.UserID)
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "GetUserFcmToken(): failed to create fcmToken")
		return resp

	}

	resp.FcmTokens = fcmTokens
	resp.Success = true
	return resp
}

func (i *UserServiceImpl) Refresh(ctx context.Context, paramIn *RefreshIn) *RefreshOut {
	resp := &RefreshOut{}
	h := helpers.HashToken(paramIn.RefreshToken)

	// Atomic: only one request can consume a given refresh token.
	repo := i.UserStorage.NewUserRepositoryWrite(ctx)
	defer repo.Rollback(ctx)

	refreshToken, err := repo.LockRefreshToken(h)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.ErrorMessage = "Refresh token not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to lock refresh token")
		return resp

	}
	now, err := helpers.TimeNow()
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to read refresh token")
		return resp

	}

	if refreshToken.ExpireAt.Before(now) || refreshToken.RevokedAt != nil {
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

	// Only an active, non-admin user can refresh here. Admin refresh tokens live in the
	// same table and must go through the admin endpoint.
	usr, err := repo.FindUserByID(refreshToken.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.ErrorMessage = "Refresh token not found"
			resp.ErrorCode = http.StatusNotFound
			return resp
		}
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to get user")
		return resp
	}
	if usr.Role == constants.RoleAdmin {
		resp.ErrorMessage = "Refresh token not found"
		resp.ErrorCode = http.StatusNotFound
		return resp
	}

	err = repo.UseRefreshToken(int(refreshToken.ID))
	if err != nil {
		helpers.HandleErr(i.Logger, paramIn.Trace, &resp.BaseOut, err, "Refresh(): failed to use refresh token")
		return resp
	}

	token, err := i.generateToken(usr.ID, usr.Email, usr.FullName, usr.Role)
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
		UserID:    usr.ID,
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
