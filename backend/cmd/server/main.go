// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/unSerori/ddd-sample-ca-go-echo/internal/composition/server"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server run error: %v", err) // 内部でExit(1)呼ばれる
	}
}

func run() error {
	// シグナルを受け取れるコンテキストを作成
	ctx, stop := signal.NotifyContext(context.Background(),
		// `Ctrl + C`と`終了要求（Dockerやk8sが投げる）`
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 設定読み込み
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// コンポジションルートの呼び出し
	app, err := server.NewApp(cfg)
	if err != nil {
		return fmt.Errorf("failed to build app: %w", err)
	}
	defer func() {
		if err := app.Close(); err != nil {
			log.Printf("failed to close app: %v", err)
		}
	}()

	// サーバ起動
	return app.Run(ctx)
}
