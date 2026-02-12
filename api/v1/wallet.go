package v1

import "github.com/gogf/gf/v2/frame/g"

type BalancesReq struct {
	g.Meta   `path:"/wallet/balances" method:"get" tags:"Wallet" summary:"List balances"`
	Currency string `json:"currency" dc:"optional currency filter"`
}

type BalanceItem struct {
	Currency  string `json:"currency"`
	Available string `json:"available"`
	Hold      string `json:"hold"`
}

type BalancesRes struct {
	Balances []BalanceItem `json:"balances"`
}

type DepositAddrReq struct {
	g.Meta   `path:"/wallet/deposit/address" method:"post" tags:"Wallet" summary:"Get deposit address"`
	Currency string `json:"currency" v:"required"`
}

type DepositAddrRes struct {
	Address string `json:"address"`
	Tag     string `json:"tag"`
}

type WithdrawReq struct {
	g.Meta   `path:"/wallet/withdraw" method:"post" tags:"Wallet" summary:"Withdraw"`
	Currency string `json:"currency" v:"required"`
	Chain    string `json:"chain"    v:"required"`
	Amount   string `json:"amount"   v:"required"`
	Address  string `json:"address"  v:"required"`
	Tag      string `json:"tag"`
	ClientID string `json:"client_withdraw_id"`
}

type WithdrawRes struct {
	WithdrawID string `json:"withdraw_id"`
	Status     string `json:"status"`
}

type TransactionsReq struct {
	g.Meta   `path:"/wallet/transactions" method:"get" tags:"Wallet" summary:"List deposit/withdraw"`
	Page     int `json:"page"     d:"1"`
	PageSize int `json:"page_size" d:"20"`
}

type TransactionItem struct {
	TxID     string `json:"tx_id"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Status   string `json:"status"`
	Ts       int64  `json:"ts"`
}

type TransactionsRes struct {
	Items []TransactionItem `json:"items"`
	Total int               `json:"total"`
}
