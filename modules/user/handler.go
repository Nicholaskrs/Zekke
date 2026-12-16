package user

import (
	"context"
	"net/http"
	"template-go/api"
	apiPublic "template-go/api/public"
	"template-go/base/constants"
	userSvc "template-go/modules/user/svc"
	"template-go/util/logtrace"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	UserService userSvc.UserService
}

func NewUserHandler(
	UserService userSvc.UserService,
) *UserHandler {
	return &UserHandler{
		UserService: UserService,
	}
}

// Login used to authorize user
func (handler *UserHandler) Login(c *gin.Context) {
	response := apiPublic.AuthResp{}
	trace := logtrace.GetLogTrace(c)
	request := apiPublic.AuthReq{}
	if err := c.ShouldBind(&request); err != nil {
		ve, ok := err.(validator.ValidationErrors)
		if !ok {
			api.ReturnInternalServerError(c, "login", constants.MethodNull, err, trace.TraceId)
			return
		}
		api.ReturnValidationError(c, "login", constants.MethodNull, &request, ve, trace.TraceId)
		return
	}

	// Call service
	authOut := handler.UserService.LoginUser(c,
		&userSvc.LoginUserIn{
			Trace:    trace,
			Username: request.Username,
			Password: request.Password,
		})
	if !authOut.BaseOut.Success {
		api.ReturnResponse(c, "login", constants.MethodNull, response, authOut.BaseOut.ErrorMessage, authOut.BaseOut.ErrorCode, trace.TraceId)
		return
	}

	auth := &apiPublic.Auth{
		Token:        authOut.Token,
		UserID:       authOut.UserID,
		UserRole:     authOut.UserRole,
		FullName:     authOut.FullName,
		Username:     authOut.Username,
		RefreshToken: authOut.RefreshToken,
	}
	response.Auth = auth

	// Send response
	api.ReturnResponse(c, "login", constants.MethodNull, response, "", http.StatusOK, trace.TraceId)
}

// Register used to register new user
func (handler *UserHandler) Register(c *gin.Context) {
	response := &apiPublic.UserRegisterResp{}
	trace := logtrace.GetLogTrace(c)

	request := apiPublic.UserRegisterReq{}
	if err := c.ShouldBind(&request); err != nil {
		ve, ok := err.(validator.ValidationErrors)
		if !ok {
			api.ReturnInternalServerError(c, "register", constants.MethodNull, err, trace.TraceId)
			return
		}
		api.ReturnValidationError(c, "register", constants.MethodNull, &request, ve, trace.TraceId)
		return
	}

	sanitizedRequest := request
	sanitizedRequest.Password = ""
	trace.Request = sanitizedRequest

	ctx, cancel := context.WithTimeout(c.Request.Context(), constants.TransactionTimeOut)
	defer cancel()

	// Call service
	authOut := handler.UserService.Register(ctx,
		&userSvc.UserRegisterIn{
			Trace:    trace,
			Username: request.Username,
			Email:    request.Email,
			Password: request.Password,
			FullName: request.FullName,
			UserRole: request.UserRole,
		},
	)
	if !authOut.BaseOut.Success {
		api.ReturnResponse(c, "register", constants.MethodNull, response, authOut.BaseOut.ErrorMessage, authOut.BaseOut.ErrorCode, trace.TraceId)
		return
	}

	// Send response
	api.ReturnResponse(c, "register", constants.MethodNull, response, "", http.StatusOK, trace.TraceId)
}

// GetUserProfile used to get user profile based on current logged user.
func (handler *UserHandler) GetUserProfile(c *gin.Context) {
	response := &apiPublic.GetUserProfileResp{}
	trace := logtrace.GetLogTrace(c)

	ctx, cancel := context.WithTimeout(c, constants.TransactionTimeOut)
	defer cancel()

	// Get current user login role and id.
	userID := c.GetInt(constants.ContextUserID)

	// Call service.
	svcOut := handler.UserService.GetUser(ctx,
		&userSvc.GetUserIn{
			Trace:  trace,
			UserID: uint(userID),
		},
	)

	if !svcOut.Success {
		api.ReturnResponse(c, "user", constants.MethodGet, response, svcOut.ErrorMessage, svcOut.ErrorCode, trace.TraceId)
		return
	}

	// Set response.
	response.User = apiPublic.ParseUser(svcOut.User)

	// Send response
	api.ReturnResponse(c, "user", constants.MethodGet, response, "", http.StatusOK, trace.TraceId)
}

// InsertFcmToken used to insert user's fcm token for firebase purpose.
func (handler *UserHandler) InsertFcmToken(c *gin.Context) {
	response := &apiPublic.InsertFcmTokenResp{}
	trace := logtrace.GetLogTrace(c)
	request := apiPublic.InsertFcmTokenReq{}
	if err := c.ShouldBind(&request); err != nil {
		ve, ok := err.(validator.ValidationErrors)
		if !ok {
			api.ReturnInternalServerError(c, "fcm token", constants.MethodCreate, err, trace.TraceId)
			return
		}
		api.ReturnValidationError(c, "fcm token", constants.MethodCreate, &request, ve, trace.TraceId)
		return
	}

	// Get current user login role and id
	userID := c.GetInt(constants.ContextUserID)

	// Call service
	authOut := handler.UserService.InsertFcmToken(c,
		&userSvc.InsertFcmTokenIn{
			Trace:  trace,
			UserID: uint(userID),
			Token:  request.Token,
		})
	if !authOut.BaseOut.Success {
		api.ReturnResponse(c, "fcm token", constants.MethodCreate, response, authOut.BaseOut.ErrorMessage, authOut.BaseOut.ErrorCode, trace.TraceId)
		return
	}

	// Send response
	api.ReturnResponse(c, "fcm token", constants.MethodCreate, response, "", http.StatusOK, trace.TraceId)
}

// DeleteFcmToken used to insert user's fcm token for firebase purpose.
func (handler *UserHandler) DeleteFcmToken(c *gin.Context) {
	response := &apiPublic.DeleteFcmTokenResp{}
	trace := logtrace.GetLogTrace(c)
	request := apiPublic.DeleteFcmTokenReq{}
	if err := c.ShouldBind(&request); err != nil {
		ve, ok := err.(validator.ValidationErrors)
		if !ok {
			api.ReturnInternalServerError(c, "fcm token", constants.MethodDelete, err, trace.TraceId)
			return
		}
		api.ReturnValidationError(c, "fcm token", constants.MethodDelete, &request, ve, trace.TraceId)
		return
	}

	// Get current user login id: users may only delete their own tokens.
	userID := c.GetInt(constants.ContextUserID)

	// Call service
	authOut := handler.UserService.DeleteFcmTokenBulk(c,
		&userSvc.DeleteFcmTokenBulkIn{
			Trace:  trace,
			UserID: uint(userID),
			Tokens: []string{request.Token},
		})
	if !authOut.BaseOut.Success {
		api.ReturnResponse(c, "login", constants.MethodNull, response, authOut.BaseOut.ErrorMessage, authOut.BaseOut.ErrorCode, trace.TraceId)
		return
	}

	// Send response
	api.ReturnResponse(c, "fcm token", constants.MethodNull, response, "", http.StatusOK, trace.TraceId)
}

// Refresh used to get new access token.
func (handler *UserHandler) Refresh(c *gin.Context) {
	response := &apiPublic.RefreshResp{}
	trace := logtrace.GetLogTrace(c)
	request := apiPublic.RefreshReq{}
	if err := c.ShouldBind(&request); err != nil {
		ve, ok := err.(validator.ValidationErrors)
		if !ok {
			api.ReturnInternalServerError(c, "refresh", constants.MethodNull, err, trace.TraceId)
			return
		}
		api.ReturnValidationError(c, "refresh", constants.MethodNull, &request, ve, trace.TraceId)
		return
	}
	ctx, cancel := context.WithTimeout(c, constants.TransactionTimeOut)
	defer cancel()

	// Call service.
	svcOut := handler.UserService.Refresh(ctx,
		&userSvc.RefreshIn{
			Trace:        trace,
			RefreshToken: request.RefreshToken,
		},
	)

	if !svcOut.Success {
		api.ReturnResponse(c, "refresh", constants.MethodNull, nil, svcOut.ErrorMessage, svcOut.ErrorCode, trace.TraceId)
		return
	}

	response = &apiPublic.RefreshResp{
		AccessToken:  svcOut.AccessToken,
		RefreshToken: svcOut.RefreshToken,
		ExpiresIn:    svcOut.ExpireIn,
	}

	// Send response
	api.ReturnResponse(c, "refresh", constants.MethodNull, response, "", http.StatusOK, trace.TraceId)
}
