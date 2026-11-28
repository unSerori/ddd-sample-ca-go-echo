package health

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	targets []Target
}

func NewHandler(targets ...Target) *Handler {
	return &Handler{
		targets: targets,
	}
}

func (h *Handler) HelloWorld(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!!"})
}

// 生存（liveness）: 応答（200）を返せていること自体が生存証明
func (h *Handler) Live(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// 受け入れ可能（readiness）: サーバの応答だけでなく、サーバが利用している各種機能・ツール・サービスなどの疎通も見る
func (h *Handler) Ready(c *echo.Context) error {
	ok := true
	for _, t := range h.targets {
		if err := t.check(c.Request().Context()); err != nil {
			ok = false
			slog.Error("failed readiness check", "name", t.Checker.Name(), "error", err)
		}
	}

	if !ok {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "service unavailable"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
