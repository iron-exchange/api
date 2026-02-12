package v1

import "github.com/gogf/gf/v2/frame/g"

type TimeReq struct {
	g.Meta `path:"/system/time" method:"get" tags:"System" summary:"Server time"`
}
type TimeRes struct {
	Ts int64 `json:"ts"`
}

type PingReq struct {
	g.Meta `path:"/system/ping" method:"get" tags:"System" summary:"Health check"`
}
type PingRes struct {
	Pong string `json:"pong"`
}
