package router

import (
	"api/internal/controller/auth"
	"api/internal/controller/market"
	"api/internal/controller/order"
	"api/internal/controller/system"
	"api/internal/controller/wallet"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Bind registers routes and middlewares.
func Bind(s *ghttp.Server) {
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			ghttp.MiddlewareHandlerResponse,
			// TODO: custom recover if needed
		)

		// Auth
		group.POST("/auth/login", auth.Auth.Login)
		group.POST("/auth/refresh", auth.Auth.Refresh)

		// Wallet
		group.GET("/wallet/balances", wallet.Wallet.Balances)
		group.POST("/wallet/deposit/address", wallet.Wallet.DepositAddress)
		group.POST("/wallet/withdraw", wallet.Wallet.Withdraw)
		group.GET("/wallet/transactions", wallet.Wallet.Transactions)

		// Orders
		group.POST("/orders", order.Order.Place)
		group.DELETE("/orders/{orderId}", order.Order.Cancel)
		group.GET("/orders/{orderId}", order.Order.Get)
		group.GET("/orders", order.Order.List)
		group.GET("/trades", order.Order.ListTrades)

		// Market (could be split without auth)
		group.GET("/market/symbols", market.Market.Symbols)
		group.GET("/market/ticker", market.Market.Ticker)
		group.GET("/market/depth", market.Market.Depth)
		group.GET("/market/kline", market.Market.Kline)

		// System
		group.GET("/system/time", system.System.Time)
		group.GET("/system/ping", system.System.Ping)

	})
}
