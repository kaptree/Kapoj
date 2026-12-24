package preferencesapi

import (
	"github.com/gin-gonic/gin"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/middleware"
	"github.com/kaptree/kapoj/apps/server/internal/preferences"
)

// RegisterRoutes mounts authenticated preference endpoints.
func RegisterRoutes(r gin.IRouter, s *preferences.Service) {
	h := &handler{svc: s}
	auth := middleware.RequireAuth()
	r.GET("/users/me/preferences", auth, h.get)
	r.PUT("/users/me/preferences", auth, h.update)
}

type handler struct {
	svc *preferences.Service
}

func currentUserID(c *gin.Context) (int64, bool) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return 0, false
	}
	return claims.UserID, true
}

func (h *handler) get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	view, err := h.svc.Get(c.Request.Context(), userID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *handler) update(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	in, ok := httpx.BindJSON[preferences.Input](c)
	if !ok {
		return
	}
	view, err := h.svc.Update(c.Request.Context(), userID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}
