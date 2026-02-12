package grpccli

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"api/api/v1"
	authpb "api/proto/authpb"
)

type authClient struct{ c authpb.AuthServiceClient }

var authCli *authClient

func Auth() *authClient {
	if authCli != nil {
		return authCli
	}
	endpoint := g.Cfg().MustGet(context.Background(), "grpc.auth.endpoint").String()
	conn, err := grpc.Dial(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	authCli = &authClient{c: authpb.NewAuthServiceClient(conn)}
	return authCli
}

func (a *authClient) Login(ctx context.Context, req *v1.LoginReq) (*authpb.LoginResponse, error) {
	return a.c.Login(ctx, &authpb.LoginRequest{Account: req.Account, Password: req.Password, MfaCode: req.MfaCode})
}

func (a *authClient) Refresh(ctx context.Context, req *v1.RefreshReq) (*authpb.RefreshResponse, error) {
	return a.c.Refresh(ctx, &authpb.RefreshRequest{RefreshToken: req.RefreshToken})
}
