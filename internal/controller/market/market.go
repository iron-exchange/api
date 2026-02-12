package market

import (
	"context"

	"api/api/v1"
	"api/internal/service/grpccli"
)

type Controller struct{}

var Market = Controller{}

func (Controller) Symbols(ctx context.Context, req *v1.SymbolsReq) (res *v1.SymbolsRes, err error) {
	resp, err := grpccli.Market().ListSymbols(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]v1.SymbolItem, len(resp.Symbols))
	for i, s := range resp.Symbols {
		items[i] = v1.SymbolItem{Symbol: s.Symbol, Base: s.Base, Quote: s.Quote, PricePrecision: s.PricePrecision, AmountPrecision: s.AmountPrecision}
	}
	return &v1.SymbolsRes{Symbols: items}, nil
}

func (Controller) Ticker(ctx context.Context, req *v1.TickerReq) (res *v1.TickerRes, err error) {
	resp, err := grpccli.Market().GetTicker(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.TickerRes{Symbol: resp.Symbol, Last: resp.Last, Bid: resp.Bid, Ask: resp.Ask, High: resp.High, Low: resp.Low, Volume: resp.Volume, Ts: resp.Ts.AsTime().UnixMilli()}, nil
}

func (Controller) Depth(ctx context.Context, req *v1.DepthReq) (res *v1.DepthRes, err error) {
	resp, err := grpccli.Market().GetDepth(ctx, req)
	if err != nil {
		return nil, err
	}
	bids := make([]v1.DepthLevel, len(resp.Bids))
	for i, b := range resp.Bids {
		bids[i] = v1.DepthLevel{Price: b.Price, Amount: b.Amount}
	}
	asks := make([]v1.DepthLevel, len(resp.Asks))
	for i, a := range resp.Asks {
		asks[i] = v1.DepthLevel{Price: a.Price, Amount: a.Amount}
	}
	return &v1.DepthRes{Bids: bids, Asks: asks, Ts: resp.Ts.AsTime().UnixMilli()}, nil
}

func (Controller) Kline(ctx context.Context, req *v1.KlineReq) (res *v1.KlineRes, err error) {
	resp, err := grpccli.Market().GetKline(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]v1.KlineItem, len(resp.Items))
	for i, k := range resp.Items {
		items[i] = v1.KlineItem{Ts: k.Ts.AsTime().UnixMilli(), Open: k.Open, High: k.High, Low: k.Low, Close: k.Close, Volume: k.Volume}
	}
	return &v1.KlineRes{Items: items}, nil
}
