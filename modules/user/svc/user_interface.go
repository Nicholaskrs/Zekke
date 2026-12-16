package svc

import (
	"context"
	dto "template-go/base/base"
	"template-go/data/model"
	"template-go/util/logtrace"
)

type UserService interface {
	// LoginUser used to authorize and authenticate user. It checks into user's username and password.
	// If user do exists, it returns generated token.
	LoginUser(ctx context.Context, request *LoginUserIn) *LoginUserOut

	// Register used to register new user. Note that register is for internal usage only.
	Register(ctx context.Context, paramIn *UserRegisterIn) *UserRegisterOut

	// GetUser will return user based on ID it'll return success false if user not exists.
	GetUser(ctx context.Context, request *GetUserIn) *GetUserOut

	InsertFcmToken(ctx context.Context, paramIn *InsertFcmTokenIn) *InsertFcmTokenOut

	DeleteFcmTokenBulk(ctx context.Context, paramIn *DeleteFcmTokenBulkIn) *DeleteFcmTokenBulkOut

	GetUserFcmToken(ctx context.Context, paramIn *GetUserFcmTokenIn) *GetUserFcmTokenOut

	// Refresh exchanges a valid refresh token for a new access token and a new refresh
	// token. The presented refresh token is consumed (rotation). It does not require
	// a valid access token, so clients can refresh after the access token expires.
	Refresh(ctx context.Context, paramIn *RefreshIn) *RefreshOut
}

type LoginUserIn struct {
	Trace    *logtrace.LogTrace
	Username string
	Password string
}

type LoginUserOut struct {
	dto.BaseOut
	Token        string
	UserID       uint
	UserRole     string
	FullName     string
	Username     string
	RefreshToken string
}

type UserRegisterIn struct {
	Trace    *logtrace.LogTrace
	Username string
	Email    string
	Password string
	FullName string
	UserRole string
}

type UserRegisterOut struct {
	dto.BaseOut
}

type GetUserIn struct {
	Trace  *logtrace.LogTrace
	UserID uint
}

type GetUserOut struct {
	dto.BaseOut
	User *model.User
}

type GetSalesUserIn struct {
	Trace  *logtrace.LogTrace
	UserID uint
}

type GetSalesUserOut struct {
	dto.BaseOut
	Users []*model.User
}

type InsertFcmTokenIn struct {
	Trace  *logtrace.LogTrace
	UserID uint
	Token  string
}

type InsertFcmTokenOut struct {
	dto.BaseOut
}

type DeleteFcmTokenBulkIn struct {
	Trace *logtrace.LogTrace
	// UserID owns the tokens; tokens of other users are never deleted.
	UserID uint
	Tokens []string
}

type DeleteFcmTokenBulkOut struct {
	dto.BaseOut
}

type GetUserFcmTokenIn struct {
	Trace  *logtrace.LogTrace
	UserID uint
}

type GetUserFcmTokenOut struct {
	dto.BaseOut
	FcmTokens []*model.FcmToken
}

type RefreshIn struct {
	Trace        *logtrace.LogTrace
	RefreshToken string
}

type RefreshOut struct {
	dto.BaseOut
	AccessToken  string
	RefreshToken string
	ExpireIn     int
}
