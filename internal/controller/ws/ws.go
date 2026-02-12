package ws

import (
	"api/internal/ws"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller wires handlers; userExtractor should read uid from auth middleware.
type Controller struct {
	Hub             *ws.Hub
	UserIDExtractor func(*ghttp.Request) string
}

func (c *Controller) Public(r *ghttp.Request)  { ws.PublicHandler(c.Hub)(r) }
func (c *Controller) Private(r *ghttp.Request) { ws.PrivateHandler(c.Hub, c.UserIDExtractor)(r) }
