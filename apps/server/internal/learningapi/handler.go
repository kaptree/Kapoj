// Package learningapi exposes learning path HTTP endpoints.
package learningapi

import (
	"errors"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/learning"
	"github.com/kaptree/kapoj/apps/server/internal/middleware"
	"github.com/kaptree/kapoj/apps/server/internal/rbac"
)

// Options 配置学习路线接口的可选依赖。
type Options struct {
	RBAC *rbac.Service
}

// auditTargetLearningPath 是内容管理审计的 target type。
const auditTargetLearningPath = "learning_path"

// RegisterRoutes mounts learning path CRUD. The router group must already run
// middleware.Authenticate so GET requests can treat guests as anonymous. 所有
// 路由都挂 LoadAccess 以派生 viewer 能力；写路由不强制权限（普通作者可写自己
// 的路线），但挂 AuditAdminAction 记录拥有 official.manage 权限者的管理审计。
func RegisterRoutes(public, api, uploads gin.IRouter, s *learning.Service, opts ...Options) {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	h := &handler{svc: s, rbac: o.RBAC}

	// resolver 为 nil 时 LoadAccess 为空操作、AuditAdminAction 不写审计；
	// 生产环境 router 始终传入 RBAC service。
	var resolver middleware.PermissionResolver
	if h.rbac != nil {
		resolver = h.rbac
	}
	load := middleware.LoadAccess(resolver)
	audit := middleware.AuditAdminAction(h.rbac, string(rbac.PermLearningPathOfficialManage), auditTargetLearningPath)

	api.GET("/learning-paths", load, h.list)
	api.GET("/learning-paths/:id", load, h.find)
	api.GET("/learning-paths/:id/tree", load, h.tree)
	api.POST("/learning-paths/:id/purchase", middleware.RequireAuth(), load, h.purchase)
	api.POST("/learning-paths/:id/recommend", middleware.RequireAuth(), load, h.recommend)
	api.DELETE("/learning-paths/:id/recommend", middleware.RequireAuth(), load, h.unrecommend)
	api.POST("/learning-paths", middleware.RequireAuth(), load, audit, h.create)
	api.PUT("/learning-paths/:id", middleware.RequireAuth(), load, audit, h.update)
	api.DELETE("/learning-paths/:id", middleware.RequireAuth(), load, audit, h.delete)
	api.POST("/learning-paths/:id/nodes", middleware.RequireAuth(), load, audit, h.createNode)
	api.PUT("/learning-paths/:id/nodes/:nodeId", middleware.RequireAuth(), load, audit, h.updateNode)
	api.DELETE("/learning-paths/:id/nodes/:nodeId", middleware.RequireAuth(), load, audit, h.deleteNode)
	api.POST("/learning-paths/:id/hide-problems", middleware.RequireAuth(), load, audit, h.hideProblems)
	public.GET("/learning-paths/:id/cover", h.cover)
	uploads.POST("/learning-paths/:id/cover", middleware.RequireAuth(), load, audit, h.uploadCover)
	uploads.DELETE("/learning-paths/:id/cover", middleware.RequireAuth(), load, audit, h.deleteCover)
}

type handler struct {
	svc  *learning.Service
	rbac *rbac.Service
}

// viewer 从 LoadAccess 写入的 Access 派生学习路线 Viewer；无 Access（游客或
// 未加载权限）返回零值。
func viewer(c *gin.Context) learning.Viewer {
	access, ok := middleware.CurrentAccess(c)
	if !ok || access == nil {
		return learning.Viewer{}
	}
	return learning.Viewer{
		UserID:            access.UserID,
		CanManageOfficial: access.Has(string(rbac.PermLearningPathOfficialManage)),
		CanViewAll:        access.Has(string(rbac.PermLearningPathAdminRead)),
	}
}

// pathID reads a positive integer path parameter; anything else is reported
// as "not found" so malformed ids reveal nothing.
func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return 0, false
	}
	return id, true
}

func (h *handler) list(c *gin.Context) {
	from, err := dateQuery(c, "createdFrom", false)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	to, err := dateQuery(c, "createdTo", true)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page, size := httpx.ParsePage(c.Request.URL.RawQuery)
	result, err := h.svc.SearchPaths(c.Request.Context(), viewer(c), learning.ListQuery{
		Keyword:         c.Query("keyword"),
		CreatedFrom:     from,
		CreatedTo:       to,
		Scope:           c.Query("scope"),
		IncludeInactive: c.Query("includeInactive") == "true",
		Mine:            c.Query("mine") == "true",
		Page:            page,
		PageSize:        size,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, result)
}

// dateQuery parses an ISO date in UTC. For createdTo it returns the exclusive
// next-day boundary so the whole selected day is included.
func dateQuery(c *gin.Context, name string, nextDay bool) (*time.Time, error) {
	raw := c.Query(name)
	if raw == "" {
		return nil, nil
	}
	value, err := time.ParseInLocation("2006-01-02", raw, time.UTC)
	if err != nil {
		return nil, httpx.ErrValidation(name + " 必须是 YYYY-MM-DD 日期")
	}
	if nextDay {
		value = value.AddDate(0, 0, 1)
	}
	return &value, nil
}

func (h *handler) find(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.svc.FindPath(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) purchase(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	result, err := h.svc.Purchase(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, result)
}

func (h *handler) recommend(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.svc.Recommend(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) unrecommend(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.svc.Unrecommend(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) create(c *gin.Context) {
	in, ok := httpx.BindJSON[learning.PathInput](c)
	if !ok {
		return
	}
	item, err := h.svc.CreatePath(c.Request.Context(), viewer(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, item)
}

func (h *handler) update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	in, ok := httpx.BindJSON[learning.PathInput](c)
	if !ok {
		return
	}
	item, err := h.svc.UpdatePath(c.Request.Context(), viewer(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.DeletePath(c.Request.Context(), viewer(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}

// nodeID reads a positive integer node id; malformed ids are reported as not
// found, matching pathID behavior.
func nodeID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("nodeId"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return 0, false
	}
	return id, true
}

func (h *handler) tree(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	tree, err := h.svc.Tree(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, tree)
}

func (h *handler) createNode(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	in, ok := httpx.BindJSON[learning.NodeInput](c)
	if !ok {
		return
	}
	item, err := h.svc.CreateNode(c.Request.Context(), viewer(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, item)
}

func (h *handler) updateNode(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	nid, ok := nodeID(c)
	if !ok {
		return
	}
	in, ok := httpx.BindJSON[learning.NodeInput](c)
	if !ok {
		return
	}
	item, err := h.svc.UpdateNode(c.Request.Context(), viewer(c), id, nid, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) uploadCover(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, uploadFormError(err))
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	defer func() { _ = file.Close() }()
	item, err := h.svc.UploadCover(c.Request.Context(), viewer(c), id, file)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) deleteCover(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.svc.DeleteCover(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

func (h *handler) cover(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	image, err := h.svc.Cover(c.Request.Context(), id)
	if errors.Is(err, learning.ErrCoverNotFound) {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Data(http.StatusOK, image.ContentType, image.Data)
}

func (h *handler) hideProblems(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	count, err := h.svc.HidePathProblems(c.Request.Context(), viewer(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"hiddenCount": count})
}

func (h *handler) deleteNode(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	nid, ok := nodeID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteNode(c.Request.Context(), viewer(c), id, nid); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"deleted": true})
}

func uploadFormError(err error) *httpx.AppError {
	var maxBytesErr *http.MaxBytesError
	switch {
	case errors.As(err, &maxBytesErr), errors.Is(err, multipart.ErrMessageTooLarge):
		return httpx.ErrValidation("上传文件过大")
	case errors.Is(err, http.ErrMissingBoundary):
		return httpx.ErrValidation("上传格式错误")
	case errors.Is(err, http.ErrMissingFile):
		return httpx.ErrValidation("缺少文件字段 file")
	default:
		return httpx.ErrValidation("上传格式错误")
	}
}
