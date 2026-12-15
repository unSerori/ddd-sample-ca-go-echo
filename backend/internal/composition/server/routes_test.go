package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/unSerori/ddd-sample-ca-go-echo/internal/platform/health"
)

// composition/serverで直接登録するエンドポイントパスに到達できるかどうか。
// 各BCはここではなく、BC側のroutes.goで行う。
func TestRegisterRoutes(t *testing.T) {
	t.Parallel()

	e := echo.New()
	registerRoutes(e, health.NewHandler(), &modules{})

	for _, path := range []string{
		"/health/live",
		"/health/ready",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("status = %v, want %d", rec.Code, http.StatusOK)
			}
		})
	}
}
