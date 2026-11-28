// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"fmt"
	"log"

	"github.com/labstack/echo/v5"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/config"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/router"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server run error: %v", err) // 内部でExit(1)呼ばれる
	}
}

func run() error {
	// 設定読み込み
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// フレームワークの実体作成
	e := echo.New()

	// ルーティング
	router.Register(e, router.Handlers{
		//
	})

	if err := e.Start(cfg.Addr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}
