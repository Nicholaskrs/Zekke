package api

type UserRegisterReq struct {
	Username string `json:"username" binding:"required,ascii,max=255"`
	Password string `json:"password" binding:"required,ascii,min=8,max=128"`
	Email    string `json:"email" binding:"required,email,max=255"`
	FullName string `json:"full_name" binding:"required,ascii,max=255"`
	UserRole string `json:"user_role" binding:"required,ascii,max=255"`
}

type UserRegisterResp struct{}

type GetUserProfileResp struct {
	User *User `json:"user"`
}

type InsertFcmTokenReq struct {
	Token string `json:"token" binding:"required,max=255"`
}
type InsertFcmTokenResp struct{}

type DeleteFcmTokenReq struct {
	Token string `json:"token" binding:"required,max=255"`
}
type DeleteFcmTokenResp struct{}
