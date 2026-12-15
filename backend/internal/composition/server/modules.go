// DIとそれの返却
// BCごとのmodule（各層の依存を一箇所で注入する）を呼び出す。

package server

type modules struct {
	// TODO: BCが増えたらここに追加
}

func newModules(_ *platform) *modules {
	return &modules{}
}
