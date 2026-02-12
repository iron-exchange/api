package order

import (
	"context"
	"strings"

	"api/api/v1"
	"api/internal/service/grpccli"
)

type Controller struct{}

var Order = Controller{}

func (Controller) Place(ctx context.Context, req *v1.PlaceOrderReq) (res *v1.PlaceOrderRes, err error) {
	resp, err := grpccli.Order().PlaceOrder(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.PlaceOrderRes{OrderID: resp.OrderID, Status: resp.Status}, nil
}

func (Controller) Cancel(ctx context.Context, req *v1.CancelOrderReq) (res *v1.CancelOrderRes, err error) {
	resp, err := grpccli.Order().CancelOrder(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.CancelOrderRes{Status: resp.Status}, nil
}

func (Controller) Get(ctx context.Context, req *v1.GetOrderReq) (res *v1.GetOrderRes, err error) {
	resp, err := grpccli.Order().GetOrder(ctx, req)
	if err != nil {
		return nil, err
	}
	return mapOrder(resp), nil
}

func (Controller) List(ctx context.Context, req *v1.ListOrdersReq) (res *v1.ListOrdersRes, err error) {
	resp, err := grpccli.Order().ListOrders(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]v1.OrderItem, len(resp.Orders))
	for i, o := range resp.Orders {
		items[i] = *mapOrder(o)
	}
	return &v1.ListOrdersRes{Orders: items, Total: int(resp.Total)}, nil
}

func (Controller) ListTrades(ctx context.Context, req *v1.ListTradesReq) (res *v1.ListTradesRes, err error) {
	resp, err := grpccli.Order().ListTrades(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]v1.TradeItem, len(resp.Trades))
	for i, t := range resp.Trades {
		items[i] = v1.TradeItem{TradeID: t.TradeID, OrderID: t.OrderID, Side: strings.ToLower(t.Side), Price: t.Price, Quantity: t.Quantity, FilledAt: t.FilledAtMs}
	}
	return &v1.ListTradesRes{Trades: items, Total: int(resp.Total)}, nil
}

func mapOrder(o *grpccli.OrderDTO) *v1.OrderItem {
	return &v1.OrderItem{
		OrderID:        o.OrderID,
		Symbol:         o.Symbol,
		Side:           strings.ToLower(o.Side),
		Type:           strings.ToLower(o.Type),
		Price:          o.Price,
		Quantity:       o.Quantity,
		FilledQuantity: o.FilledQuantity,
		Status:         strings.ToLower(o.Status),
		CreatedAt:      o.CreatedAtMs,
		UpdatedAt:      o.UpdatedAtMs,
	}
}
