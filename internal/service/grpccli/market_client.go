package grpccli

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"api/api/v1"
	marketpb "api/proto/marketpb"
)

type marketClient struct{ c marketpb.MarketServiceClient }

var marketCli *marketClient

func Market() *marketClient {
	if marketCli != nil {
		return marketCli
	}
	endpoint := g.Cfg().MustGet(context.Background(), "grpc.market.endpoint").String()
	conn, err := grpc.Dial(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	marketCli = &marketClient{c: marketpb.NewMarketServiceClient(conn)}
	return marketCli
}

func (m *marketClient) ListSymbols(ctx context.Context, req *v1.SymbolsReq) (*marketpb.ListSymbolsResponse, error) {
	return m.c.ListSymbols(ctx, &marketpb.ListSymbolsRequest{})
}

func (m *marketClient) GetTicker(ctx context.Context, req *v1.TickerReq) (*marketpb.GetTickerResponse, error) {
	return m.c.GetTicker(ctx, &marketpb.GetTickerRequest{Symbol: req.Symbol})
}

func (m *marketClient) GetDepth(ctx context.Context, req *v1.DepthReq) (*marketpb.GetDepthResponse, error) {
	return m.c.GetDepth(ctx, &marketpb.GetDepthRequest{Symbol: req.Symbol, Level: req.Level})
}

func (m *marketClient) GetKline(ctx context.Context, req *v1.KlineReq) (*marketpb.GetKlineResponse, error) {
	return m.c.GetKline(ctx, &marketpb.GetKlineRequest{Symbol: req.Symbol, Interval: req.Interval, Limit: req.Limit})
}
