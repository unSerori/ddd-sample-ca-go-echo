// 各BCのルーティングを呼び出し、全体のルーティング登録を行う。

package server

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/platform/health"
)

func registerRoutes(e *echo.Echo, h *health.Handler, mods *modules) {
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	routing(e, h, mods)
}

func routing(e *echo.Echo, h *health.Handler, _ *modules) {
	hg := e.Group("/health")
	hg.GET("/live", h.Live)
	hg.GET("/ready", h.Ready)

	// TODO: ここに各BCのものを追加。
}
