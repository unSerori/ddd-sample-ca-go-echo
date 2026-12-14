// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/composition/server"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/config"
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

	// DIコンテナ
	c, err := server.New(cfg)
	if err != nil {
		return fmt.Errorf("failed to build container: %w", err)
	}
	defer func() {
		if err := c.Close(); err != nil {
			log.Printf("failed to close di container: %v", err)
		}
	}()

	// フレームワークの実体作成
	e := echo.New()

	// ルーティング
	server.Register(e, server.Handlers{
		Health: c.Health,
	})

	// 起動準備（シグナルを受け取れるコンテキストを作成）
	ctx, stop := signal.NotifyContext(context.Background(),
		// `Ctrl + C`と`終了要求（Dockerやk8sが投げる）`
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 起動
	sc := echo.StartConfig{
		Address: cfg.Addr,
	}
	if err := sc.Start(ctx, e); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}
