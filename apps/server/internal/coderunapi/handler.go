package coderunapi

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kaptree/kapoj/apps/server/internal/coderun"
	"github.com/kaptree/kapoj/apps/server/internal/coderunevents"
	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/middleware"
	"github.com/kaptree/kapoj/apps/server/internal/rbac"
)

// RegisterRoutes mounts the online run endpoints. r must already run the
// authentication middleware, which permits guests; write/read endpoints
// require a logged-in user explicitly.
func RegisterRoutes(r gin.IRouter, s *coderun.Service, streamer coderunevents.Streamer, rbacSvc *rbac.Service) {
	h := &handler{svc: s, streamer: streamer, rbac: rbacSvc}
	var resolver middleware.PermissionResolver
	if rbacSvc != nil {
		resolver = rbacSvc
	}
	load := middleware.LoadAccess(resolver)
	r.GET("/runs/stream", h.stream)
	r.GET("/runs", middleware.RequireAuth(), load, h.list)
	r.GET("/runs/:id", middleware.RequireAuth(), load, h.detail)
	r.POST("/problems/:id/runs", middleware.RequireAuth(), load, h.create)
	// Convenience alias for a problem-scoped run history; still strictly the
	// current user's own records.
	r.GET("/problems/:id/runs", middleware.RequireAuth(), load, h.listForProblem)
}

type handler struct {
	svc      *coderun.Service
	streamer coderunevents.Streamer
	rbac     *rbac.Service
}

func viewer(c *gin.Context) coderun.Viewer {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		return coderun.Viewer{}
	}
	v := coderun.Viewer{UserID: claims.UserID}
	if access, ok := middleware.CurrentAccess(c); ok && access != nil {
		v.CanViewHiddenProblems = access.Has(string(rbac.PermProblemViewHidden))
		v.CanManageContest = access.Has(string(rbac.PermContestUpdate))
	}
	return v
}

func optionalInt64(c *gin.Context, name string) (int64, bool, error) {
	raw := c.Query(name)
	if raw == "" {
		return 0, false, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, false, httpx.ErrValidation(name + " 必须是整数")
	}
	return n, true, nil
}

func pathID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return 0, false
	}
	return id, true
}

func (h *handler) create(c *gin.Context) {
	problemID, ok := pathID(c, "id")
	if !ok {
		return
	}
	in, ok := httpx.BindJSON[coderun.Input](c)
	if !ok {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	run, err := h.svc.Create(c.Request.Context(), viewer(c), claims.UserID, problemID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, coderun.ToCreated(run))
}

func (h *handler) detail(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	detail, err := h.svc.Detail(c.Request.Context(), claims.UserID, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, detail)
}

func (h *handler) list(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	filter := coderun.ListFilter{}
	if v, ok, err := optionalInt64(c, "problemId"); err != nil {
		httpx.Fail(c, err)
		return
	} else if ok {
		filter.ProblemID = v
	}
	if v, ok, err := optionalInt64(c, "contestId"); err != nil {
		httpx.Fail(c, err)
		return
	} else if ok {
		filter.ContestID = &v
	}
	page, size := httpx.ParsePage(c.Request.URL.RawQuery)
	result, err := h.svc.List(c.Request.Context(), claims.UserID, filter, page, size)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, result)
}

func (h *handler) listForProblem(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	problemID, ok := pathID(c, "id")
	if !ok {
		return
	}
	filter := coderun.ListFilter{ProblemID: problemID}
	if v, ok, err := optionalInt64(c, "contestId"); err != nil {
		httpx.Fail(c, err)
		return
	} else if ok {
		filter.ContestID = &v
	}
	page, size := httpx.ParsePage(c.Request.URL.RawQuery)
	result, err := h.svc.List(c.Request.Context(), claims.UserID, filter, page, size)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, result)
}

func (h *handler) stream(c *gin.Context) {
	if h.streamer == nil {
		httpx.Fail(c, httpx.ErrUnavailable)
		return
	}
	events, err := h.streamer.Subscribe(c.Request.Context())
	if err != nil {
		httpx.Fail(c, httpx.ErrUnavailable)
		return
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(200)
	if _, err := fmt.Fprint(c.Writer, ": connected\n\n"); err != nil {
		return
	}
	c.Writer.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			data, _ := json.Marshal(event)
			if _, err := fmt.Fprintf(c.Writer, "data: %s\n\n", data); err != nil {
				return
			}
			c.Writer.Flush()
		case <-ticker.C:
			if _, err := fmt.Fprint(c.Writer, ": keep-alive\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		}
	}
}
