// エンドポイントとして公開するものをここで登録
// 公開したいハンドラを作成した場合、それをHandlersに追加し、routing()で登録する。
package router

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Handlers struct{}

func Register(e *echo.Echo, h Handlers) {
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	routing(e, h)
}

func routing(e *echo.Echo, h Handlers) {
	e.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
	})
}
