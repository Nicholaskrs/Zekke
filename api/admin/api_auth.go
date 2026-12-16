package api

type AuthReq struct {
	Username string `json:"username" binding:"required,ascii,max=255"`
	Password string `json:"password" binding:"required,ascii,max=128"`
}

type AuthResp struct {
	*Auth
}

type RefreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type ChangePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required,max=128"`
	NewPassword string `json:"new_password" binding:"required,ascii,min=8,max=128"`
}

type ChangePasswordResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type RegisterNewAdminReq struct {
	Username       string `json:"username" binding:"required,ascii,max=255"`
	Password       string `json:"password" binding:"required,ascii,min=8,max=128"`
	Email          string `json:"email" binding:"required,email,max=255"`
	FullName       string `json:"full_name" binding:"required,ascii,max=255"`
	PrivilegeGroup string `json:"privilege_group" binding:"required,ascii,max=255"`
}

type RegisterNewAdminResp struct {
}
