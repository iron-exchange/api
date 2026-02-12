package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta   `path:"/auth/login" method:"post" tags:"Auth" summary:"Login"`
	Account  string `json:"account"  v:"required"`
	Password string `json:"password" v:"required"`
	MfaCode  string `json:"mfa_code"`
}

type LoginRes struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type RefreshReq struct {
	g.Meta       `path:"/auth/refresh" method:"post" tags:"Auth" summary:"Refresh token"`
	RefreshToken string `json:"refresh_token" v:"required"`
}

type RefreshRes = LoginRes
