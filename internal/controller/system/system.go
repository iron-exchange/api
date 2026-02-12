package system

import (
	"context"
	"time"

	"api/api/v1"
)

type Controller struct{}

var System = Controller{}

func (Controller) Time(ctx context.Context, req *v1.TimeReq) (res *v1.TimeRes, err error) {
	return &v1.TimeRes{Ts: time.Now().UnixMilli()}, nil
}

func (Controller) Ping(ctx context.Context, req *v1.PingReq) (res *v1.PingRes, err error) {
	return &v1.PingRes{Pong: "pong"}, nil
}
