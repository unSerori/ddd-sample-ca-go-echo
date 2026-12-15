// 基盤インフラ生成

package server

import "github.com/unSerori/ddd-sample-ca-go-echo/internal/config"

type platform struct {
	// TODO: DBなど。
}

func newPlatform(_ *config.Config, _ *closers) (*platform, error) {
	return &platform{}, nil
}
