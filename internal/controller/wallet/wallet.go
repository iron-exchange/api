package wallet

import (
	"context"

	"api/api/v1"
	"api/internal/service/grpccli"
)

type Controller struct{}

var Wallet = Controller{}

func (Controller) Balances(ctx context.Context, req *v1.BalancesReq) (res *v1.BalancesRes, err error) {
	resp, err := grpccli.Wallet().GetBalances(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]v1.BalanceItem, len(resp.Balances))
	for i, b := range resp.Balances {
		items[i] = v1.BalanceItem{Currency: b.Currency, Available: b.Available, Hold: b.Hold}
	}
	return &v1.BalancesRes{Balances: items}, nil
}

func (Controller) DepositAddress(ctx context.Context, req *v1.DepositAddrReq) (res *v1.DepositAddrRes, err error) {
	resp, err := grpccli.Wallet().GetDepositAddress(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.DepositAddrRes{Address: resp.Address, Tag: resp.Tag}, nil
}

func (Controller) Withdraw(ctx context.Context, req *v1.WithdrawReq) (res *v1.WithdrawRes, err error) {
	resp, err := grpccli.Wallet().Withdraw(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.WithdrawRes{WithdrawID: resp.WithdrawId, Status: resp.Status}, nil
}

func (Controller) Transactions(ctx context.Context, req *v1.TransactionsReq) (res *v1.TransactionsRes, err error) {
	resp, err := grpccli.Wallet().ListTransactions(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]v1.TransactionItem, len(resp.Items))
	for i, t := range resp.Items {
		items[i] = v1.TransactionItem{TxID: t.TxId, Type: t.Type, Currency: t.Currency, Amount: t.Amount, Status: t.Status, Ts: t.CreatedAt.AsTime().UnixMilli()}
	}
	return &v1.TransactionsRes{Items: items, Total: int(resp.Total)}, nil
}
