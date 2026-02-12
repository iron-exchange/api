package v1

import "github.com/gogf/gf/v2/frame/g"

type SymbolsReq struct {
	g.Meta `path:"/market/symbols" method:"get" tags:"Market" summary:"List symbols"`
}

type SymbolItem struct {
	Symbol          string `json:"symbol"`
	Base            string `json:"base"`
	Quote           string `json:"quote"`
	PricePrecision  int32  `json:"price_precision"`
	AmountPrecision int32  `json:"amount_precision"`
}

type SymbolsRes struct {
	Symbols []SymbolItem `json:"symbols"`
}

type TickerReq struct {
	g.Meta `path:"/market/ticker" method:"get" tags:"Market" summary:"Get ticker"`
	Symbol string `json:"symbol" v:"required"`
}

type TickerRes struct {
	Symbol string `json:"symbol"`
	Last   string `json:"last"`
	Bid    string `json:"bid"`
	Ask    string `json:"ask"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Volume string `json:"volume"`
	Ts     int64  `json:"ts"`
}

type DepthReq struct {
	g.Meta `path:"/market/depth" method:"get" tags:"Market" summary:"Order book depth"`
	Symbol string `json:"symbol" v:"required"`
	Level  int32  `json:"level"  d:"50"`
}

type DepthLevel struct {
	Price  string `json:"price"`
	Amount string `json:"amount"`
}
type DepthRes struct {
	Bids []DepthLevel `json:"bids"`
	Asks []DepthLevel `json:"asks"`
	Ts   int64        `json:"ts"`
}

type KlineReq struct {
	g.Meta   `path:"/market/kline" method:"get" tags:"Market" summary:"Kline"`
	Symbol   string `json:"symbol" v:"required"`
	Interval string `json:"interval" v:"required"`
	Limit    int32  `json:"limit" d:"500"`
}

type KlineItem struct {
	Ts     int64  `json:"ts"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume string `json:"volume"`
}

type KlineRes struct {
	Items []KlineItem `json:"items"`
}
