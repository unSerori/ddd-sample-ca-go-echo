package config

import (
	"cmp"
	"os"
)

type Config struct {
	Addr string
}

func Load() (*Config, error) {
	return &Config{
		Addr: ":" + port(),
	}, nil // 現状nilを返しているが、将来値とその検証が増えた場合は、構造体インスタンス生成前にiferrして早期リターンする。
}

func port() string {
	return cmp.Or(os.Getenv("PORT"), "1323")
}
