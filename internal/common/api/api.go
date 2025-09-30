package api

import (
	"github.com/eragon-mdi/wallet/internal/common/server"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "github.com/eragon-mdi/wallet/docs"
)

type Transport interface {
	RestTransport
}

type RestTransport interface {
	WalletTransport
	HTTPErrorHandler(err error, c echo.Context)
}

type WalletTransport interface {
	ChangeWalletBalance(echo.Context) error
	GetWalletBalance(echo.Context) error
}

func RegisterRoutes(s server.Server, t Transport) {
	e := s.REST()
	e.HTTPErrorHandler = t.HTTPErrorHandler

	g := e.Group("/api/v1")

	regWalletRESTRoutes(g, t)

	// дока в свагере
	g.GET("/swagger*", echoSwagger.WrapHandler)
}

func regWalletRESTRoutes(g *echo.Group, t WalletTransport) {
	g.POST("/wallet", t.ChangeWalletBalance)
	g.GET("/wallets/:id", t.GetWalletBalance)
}
