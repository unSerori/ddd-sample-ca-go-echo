// DIコンテナ
// 各層の依存を一箇所で注入する。
// ハンドラが増えた場合、それをContainerに追加し、ハンドラが依存するものをNewで渡す。
package container

import (
	"errors"

	"github.com/unSerori/ddd-sample-ca-go-echo/internal/config"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/health"
)

// 各ハンドラとContainerを破棄するときの処理を持たせる
type Container struct {
	Health *health.Handler

	closers []func() error
}

func New(cfg *config.Config) (*Container, error) {
	c := &Container{}

	// 共通インフラ
	// TODO: 作成してclose登録。（DBなど。）

	// 各種BCやそのハンドラごとのDI

	// 全体
	c.Health = health.NewHandler() // 確認すべき依存が増えたら、ここで疎通処理（target）を渡す // TODO: 直近だと、DBが増えたらここ更新

	// TODO: ここに各種BCごとのハンドラとそのDIを追加

	return c, nil
}

func (c *Container) Close() error {
	var errs []error
	for i := len(c.closers) - 1; i >= 0; i-- { // 依存している側から破棄
		errs = append(errs, c.closers[i]())
	}

	return errors.Join(errs...)
}
