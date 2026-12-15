// アプリ本体。

// サーバアプリケーションのComposition Root
package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/labstack/echo/v5"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/config"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/platform/health"
)

// コンポジションルートの成果物であり、アプリケーション自体。
// 設定、App自体が管理するフレームワーク群、破棄処理を持つ。
// フレームワークはhttpServer, grpcServer,,,のように持つ。
type App struct {
	// 設定
	cfg *config.Config

	// フレームワーク

	// HTTP Server
	httpServer *echo.Echo

	// 破棄処理
	closers *closers
}

func NewApp(cfg *config.Config) (_ *App, err error) {
	cls := &closers{}
	defer func() {
		if err != nil {
			err = errors.Join(err, cls.closeAll()) // Newのエラーとそれによる破棄処理のエラーをまとめて返す
		}
	}()

	// 共通インフラ作成
	pf, err := newPlatform(cfg, cls)
	if err != nil {
		return nil, err // 作成時のエラーもdeferで回収する。
	}

	// BCたちのDI
	mods := newModules(pf)

	// BC以外（全体のもの）
	healthHandler := health.NewHandler() // 確認すべき依存が増えたら、ここで疎通処理（target）を渡す // TODO: 直近だと、DBが増えたらここ更新

	// フレームワークの実体作成
	e := echo.New()

	// ルーティング
	registerRoutes(e, healthHandler, mods)

	// 起動設定

	return &App{
		cfg:        cfg,
		httpServer: e,
		closers:    cls,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	sc := echo.StartConfig{
		Address: a.cfg.Addr,
	}
	if err := sc.Start(ctx, a.httpServer); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

func (a *App) Close() error {
	return a.closers.closeAll()
}
