package adminapi

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/systeminfo"
)

// SystemReader 抽象系统状态采集，便于 handler 测试注入固定快照。
type SystemReader interface {
	Collect(ctx context.Context) systeminfo.Snapshot
}

// systemStatus 返回部署服务器系统状态；不可用指标由 snapshot 中的 null 表示。
func (h *handler) systemStatus(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	httpx.OK(c, h.system.Collect(c.Request.Context()))
}
