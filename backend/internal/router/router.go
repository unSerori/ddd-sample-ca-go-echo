// エンドポイントとして公開するものをここで登録
// 公開したいハンドラを作成した場合、それをHandlersに追加し、routing()で登録する。
package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/health"
)

type Handlers struct {
	Health *health.Handler
}

func Register(e *echo.Echo, h Handlers) {
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	routing(e, h)
}

func routing(e *echo.Echo, h Handlers) {
	e.GET("/", h.Health.HelloWorld)

	health := e.Group("/health")
	health.GET("/live", h.Health.Live)
	health.GET("/ready", h.Health.Ready)
}
