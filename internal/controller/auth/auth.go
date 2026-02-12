package auth

import (
	"context"

	"api/api/v1"
	"api/internal/service/grpccli"
)

type Controller struct{}

var Auth = Controller{}

func (Controller) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	resp, err := grpccli.Auth().Login(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.LoginRes{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
	}, nil
}

func (Controller) Refresh(ctx context.Context, req *v1.RefreshReq) (res *v1.RefreshRes, err error) {
	resp, err := grpccli.Auth().Refresh(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.RefreshRes{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
	}, nil
}
