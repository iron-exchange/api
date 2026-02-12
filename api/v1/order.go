package v1

import "github.com/gogf/gf/v2/frame/g"

type PlaceOrderReq struct {
	g.Meta      `path:"/orders" method:"post" tags:"Order" summary:"Place order"`
	Symbol      string `json:"symbol" v:"required"`
	Side        string `json:"side"   v:"required|in:buy,sell"`
	Type        string `json:"type"   v:"required|in:limit,market"`
	Price       string `json:"price"  v:"required-if:type,limit"`
	Quantity    string `json:"quantity" v:"required"`
	TimeInForce string `json:"tif"    v:"in:GTC,IOC,FOK"`
	ClientOID   string `json:"client_order_id"`
}

type PlaceOrderRes struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

type CancelOrderReq struct {
	g.Meta  `path:"/orders/{orderId}" method:"delete" tags:"Order" summary:"Cancel order"`
	OrderID string `json:"orderId" v:"required" in:"path"`
}

type CancelOrderRes struct {
	Status string `json:"status"`
}

type GetOrderReq struct {
	g.Meta  `path:"/orders/{orderId}" method:"get" tags:"Order" summary:"Get order"`
	OrderID string `json:"orderId" v:"required" in:"path"`
}

type OrderItem struct {
	OrderID        string `json:"order_id"`
	Symbol         string `json:"symbol"`
	Side           string `json:"side"`
	Type           string `json:"type"`
	Price          string `json:"price"`
	Quantity       string `json:"quantity"`
	FilledQuantity string `json:"filled_quantity"`
	Status         string `json:"status"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}

type GetOrderRes = OrderItem

type ListOrdersReq struct {
	g.Meta   `path:"/orders" method:"get" tags:"Order" summary:"List orders"`
	Status   []string `json:"status" dc:"NEW,PARTIALLY_FILLED,FILLED,CANCELED,REJECTED"`
	Page     int      `json:"page" d:"1"`
	PageSize int      `json:"page_size" d:"20"`
}

type ListOrdersRes struct {
	Orders []OrderItem `json:"orders"`
	Total  int         `json:"total"`
}

type ListTradesReq struct {
	g.Meta   `path:"/trades" method:"get" tags:"Order" summary:"List trades"`
	Symbol   string `json:"symbol"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"page_size" d:"20"`
}

type TradeItem struct {
	TradeID  string `json:"trade_id"`
	OrderID  string `json:"order_id"`
	Side     string `json:"side"`
	Price    string `json:"price"`
	Quantity string `json:"quantity"`
	FilledAt int64  `json:"filled_at"`
}

type ListTradesRes struct {
	Trades []TradeItem `json:"trades"`
	Total  int         `json:"total"`
}
