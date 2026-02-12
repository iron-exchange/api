package grpccli

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"api/api/v1"
	walletpb "api/proto/walletpb"
)

type walletClient struct{ c walletpb.WalletServiceClient }

var walletCli *walletClient

func Wallet() *walletClient {
	if walletCli != nil {
		return walletCli
	}
	endpoint := g.Cfg().MustGet(context.Background(), "grpc.wallet.endpoint").String()
	conn, err := grpc.Dial(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	walletCli = &walletClient{c: walletpb.NewWalletServiceClient(conn)}
	return walletCli
}

func (w *walletClient) GetBalances(ctx context.Context, req *v1.BalancesReq) (*walletpb.GetBalancesResponse, error) {
	return w.c.GetBalances(ctx, &walletpb.GetBalancesRequest{UserId: ctxUserID(ctx), Currency: req.Currency})
}

func (w *walletClient) GetDepositAddress(ctx context.Context, req *v1.DepositAddrReq) (*walletpb.GetDepositAddressResponse, error) {
	return w.c.GetDepositAddress(ctx, &walletpb.GetDepositAddressRequest{UserId: ctxUserID(ctx), Currency: req.Currency})
}

func (w *walletClient) Withdraw(ctx context.Context, req *v1.WithdrawReq) (*walletpb.WithdrawResponse, error) {
	return w.c.Withdraw(ctx, &walletpb.WithdrawRequest{UserId: ctxUserID(ctx), Currency: req.Currency, Chain: req.Chain, Amount: req.Amount, Address: req.Address, Tag: req.Tag, ClientWithdrawId: req.ClientID})
}

func (w *walletClient) ListTransactions(ctx context.Context, req *v1.TransactionsReq) (*walletpb.ListTransactionsResponse, error) {
	return w.c.ListTransactions(ctx, &walletpb.ListTransactionsRequest{UserId: ctxUserID(ctx), Page: int32(req.Page), PageSize: int32(req.PageSize)})
}
