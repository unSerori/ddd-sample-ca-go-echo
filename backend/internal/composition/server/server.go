// DIコンテナ
// 各層の依存を一箇所で注入する。
// ハンドラが増えた場合、それをContainerに追加し、ハンドラが依存するものをNewで渡す。
package server

import (
	"errors"

	"github.com/unSerori/ddd-sample-ca-go-echo/internal/config"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/platform/health"
)

// Newでは最後に構造体をインスタンス化するため、それとは別にあらかじめ破棄処理を入れる場所を用意する。
// これがないと、Newが失敗してまだContainerが未作成の段階で破棄する時に困る。
//
// この構造体は、共通インフラの作成に付随する破棄処理を適宜追加するための入れ物のため、初期化時のフィールド省略前提。
//
//exhaustruct:optional
type closers struct {
	cls []func() error
}

func (c *closers) add(cl func() error) { //nolint:unused // TODO: 追加する破棄処理が現状ないため未使用
	c.cls = append(c.cls, cl)
}

func (c *closers) closeAll() error {
	var errs []error
	for i := len(c.cls) - 1; i >= 0; i-- { // 依存している側から破棄
		errs = append(errs, c.cls[i]())
	}

	return errors.Join(errs...) // 各破棄処理のエラーをまとめて返す
}

// 各ハンドラと破棄処理を持たせる
type Container struct {
	Health *health.Handler

	closers *closers
}

// TODO: 将来的に共通インフラ生成時に使うcfgは、現状使っていないのでブランク識別子で一時的に捨てる
func New(_ *config.Config) (_ *Container, err error) {
	cls := &closers{}
	defer func() {
		if err != nil {
			err = errors.Join(err, cls.closeAll()) // Newのエラーとそれによる破棄処理のエラーをまとめて返す
		}
	}()

	// 共通インフラ（作成してcls.add()でcl登録）
	// TODO: DBなど。

	// 各種BCやそのハンドラごとのDI

	// 全体
	healthHandler := health.NewHandler() // 確認すべき依存が増えたら、ここで疎通処理（target）を渡す // TODO: 直近だと、DBが増えたらここ更新

	// TODO: ここに各種BCごとのハンドラとそのDIを追加

	return &Container{
		Health: healthHandler,

		closers: cls,
	}, nil
}

func (c *Container) Close() error {
	return c.closers.closeAll()
}
