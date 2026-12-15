// Appの終了

package server

import "errors"

// NewAppでは最後に構造体をインスタンス化するため、それとは別にあらかじめ破棄処理を入れる場所を用意する。
// これがないと、NewAppが失敗してまだAppが未作成の段階で破棄する時に困るため、Appより先に作る。
//
// この構造体は、共通インフラの作成に付随する破棄処理を適宜追加するための入れ物のため、初期化時のフィールド省略前提。
//
//exhaustruct:optional
type closers struct {
	cls []func() error
}

// 処理の追加登録
func (c *closers) add(cl func() error) { //nolint:unused // TODO: 追加する破棄処理が現状ないため未使用
	c.cls = append(c.cls, cl)
}

// すべての終了処理を逆順に実行
func (c *closers) closeAll() error {
	var errs []error
	for i := len(c.cls) - 1; i >= 0; i-- { // 依存している側から破棄
		errs = append(errs, c.cls[i]())
	}

	return errors.Join(errs...) // 各破棄処理のエラーをまとめて返す
}
