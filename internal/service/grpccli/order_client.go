package grpccli

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"api/api/v1"
	orderpb "api/proto/orderpb"
)

type orderClient struct{ c orderpb.OrderServiceClient }

var orderCli *orderClient

func Order() *orderClient {
	if orderCli != nil {
		return orderCli
	}
	endpoint := g.Cfg().MustGet(context.Background(), "grpc.order.endpoint").String()
	conn, err := grpc.Dial(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	orderCli = &orderClient{c: orderpb.NewOrderServiceClient(conn)}
	return orderCli
}

func (o *orderClient) PlaceOrder(ctx context.Context, req *v1.PlaceOrderReq) (*OrderPlaceResp, error) {
	resp, err := o.c.PlaceOrder(ctx, &orderpb.PlaceOrderRequest{
		UserId:        ctxUserID(ctx),
		Symbol:        req.Symbol,
		Side:          sideFromString(req.Side),
		Type:          orderTypeFromString(req.Type),
		Price:         req.Price,
		Quantity:      req.Quantity,
		Tif:           tifFromString(req.TimeInForce),
		ClientOrderId: req.ClientOID,
	})
	if err != nil {
		return nil, err
	}
	return &OrderPlaceResp{OrderID: resp.OrderId, Status: resp.Status.String()}, nil
}

func (o *orderClient) CancelOrder(ctx context.Context, req *v1.CancelOrderReq) (*OrderCancelResp, error) {
	resp, err := o.c.CancelOrder(ctx, &orderpb.CancelOrderRequest{UserId: ctxUserID(ctx), OrderId: req.OrderID})
	if err != nil {
		return nil, err
	}
	return &OrderCancelResp{Status: resp.Status.String()}, nil
}

func (o *orderClient) GetOrder(ctx context.Context, req *v1.GetOrderReq) (*OrderDTO, error) {
	resp, err := o.c.GetOrder(ctx, &orderpb.GetOrderRequest{UserId: ctxUserID(ctx), OrderId: req.OrderID})
	if err != nil {
		return nil, err
	}
	return mapOrderDTO(resp), nil
}

func (o *orderClient) ListOrders(ctx context.Context, req *v1.ListOrdersReq) (*OrderListResp, error) {
	statuses := make([]orderpb.OrderStatus, len(req.Status))
	for i, s := range req.Status {
		statuses[i] = orderStatusFromString(s)
	}
	resp, err := o.c.ListOrders(ctx, &orderpb.ListOrdersRequest{UserId: ctxUserID(ctx), Status: statuses, Page: int32(req.Page), PageSize: int32(req.PageSize)})
	if err != nil {
		return nil, err
	}
	items := make([]*OrderDTO, len(resp.Orders))
	for i, o := range resp.Orders {
		items[i] = mapOrderDTO(o)
	}
	return &OrderListResp{Orders: items, Total: int(resp.Total)}, nil
}

func (o *orderClient) ListTrades(ctx context.Context, req *v1.ListTradesReq) (*TradeListResp, error) {
	resp, err := o.c.ListTrades(ctx, &orderpb.ListTradesRequest{UserId: ctxUserID(ctx), Symbol: req.Symbol, Page: int32(req.Page), PageSize: int32(req.PageSize)})
	if err != nil {
		return nil, err
	}
	items := make([]*TradeDTO, len(resp.Trades))
	for i, t := range resp.Trades {
		items[i] = &TradeDTO{TradeID: t.TradeId, OrderID: t.OrderId, Side: strings.ToLower(t.Side.String()), Price: t.Price, Quantity: t.Quantity, FilledAtMs: t.FilledAt.AsTime().UnixMilli()}
	}
	return &TradeListResp{Trades: items, Total: int(resp.Total)}, nil
}

// DTOs for controller layer
type OrderDTO struct {
	OrderID        string
	Symbol         string
	Side           string
	Type           string
	Price          string
	Quantity       string
	FilledQuantity string
	Status         string
	CreatedAtMs    int64
	UpdatedAtMs    int64
}

type OrderPlaceResp struct{ OrderID, Status string }
type OrderCancelResp struct{ Status string }
type OrderListResp struct {
	Orders []*OrderDTO
	Total  int
}

type TradeDTO struct {
	TradeID    string
	OrderID    string
	Side       string
	Price      string
	Quantity   string
	FilledAtMs int64
}
type TradeListResp struct {
	Trades []*TradeDTO
	Total  int
}

// helpers
func mapOrderDTO(o *orderpb.GetOrderResponse) *OrderDTO {
	return &OrderDTO{
		OrderID:        o.OrderId,
		Symbol:         o.Symbol,
		Side:           strings.ToLower(o.Side.String()),
		Type:           strings.ToLower(o.Type.String()),
		Price:          o.Price,
		Quantity:       o.Quantity,
		FilledQuantity: o.FilledQuantity,
		Status:         strings.ToLower(o.Status.String()),
		CreatedAtMs:    o.CreatedAt.AsTime().UnixMilli(),
		UpdatedAtMs:    o.UpdatedAt.AsTime().UnixMilli(),
	}
}

func sideFromString(s string) orderpb.Side {
	if v, ok := orderpb.Side_value[strings.ToUpper(s)]; ok {
		return orderpb.Side(v)
	}
	return orderpb.Side_SIDE_BUY
}
func orderTypeFromString(s string) orderpb.OrderType {
	if v, ok := orderpb.OrderType_value[strings.ToUpper(s)]; ok {
		return orderpb.OrderType(v)
	}
	return orderpb.OrderType_ORDER_TYPE_LIMIT
}
func orderStatusFromString(s string) orderpb.OrderStatus {
	if v, ok := orderpb.OrderStatus_value[strings.ToUpper(s)]; ok {
		return orderpb.OrderStatus(v)
	}
	return orderpb.OrderStatus_NEW
}
func tifFromString(s string) orderpb.TimeInForce {
	if v, ok := orderpb.TimeInForce_value[strings.ToUpper(s)]; ok {
		return orderpb.TimeInForce(v)
	}
	return orderpb.TimeInForce_TIF_GTC
}
