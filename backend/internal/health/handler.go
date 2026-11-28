package health

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) HelloWorld(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "Hello, World!!"})
}

// 生存（liveness）: 応答（200）を返せていること自体が生存証明
func (h *Handler) Live(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
