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
