// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server run error: %v", err) // 内部でExit(1)呼ばれる
	}
}

func run() error {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!"})
	})

	if err := e.Start(":1323"); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}
