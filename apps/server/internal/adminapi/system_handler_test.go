package adminapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/kaptree/kapoj/apps/server/internal/adminapi"
	"github.com/kaptree/kapoj/apps/server/internal/rbac"
	"github.com/kaptree/kapoj/apps/server/internal/systeminfo"
)

type fakeSystem struct{ snap systeminfo.Snapshot }

func (f fakeSystem) Collect(context.Context) systeminfo.Snapshot { return f.snap }

func TestAdminSystemStatus(t *testing.T) {
	usage := 12.3
	total := int64(1000)
	used := int64(400)
	percent := 40.0
	f := newFixture(t, adminapi.Options{System: fakeSystem{snap: systeminfo.Snapshot{
		Hostname: "kapoj-test", OS: "linux", Arch: "amd64",
		CPU:         systeminfo.CPUSnapshot{Cores: 8, UsagePercent: &usage},
		Memory:      systeminfo.MemorySnapshot{TotalBytes: &total, UsedBytes: &used, UsagePercent: &percent},
		Disk:        systeminfo.DiskSnapshot{Path: "/", TotalBytes: &total, UsedBytes: &used, UsagePercent: &percent},
		CollectedAt: time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC),
	}}})
	_, token := f.user(t, "super_system", rbac.RoleCodeSuperAdmin)

	w, resp := f.do(http.MethodGet, "/api/admin/system", token, "")
	requireStatus(t, w, resp, http.StatusOK)
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	data := resp["data"].(map[string]any)
	assert.Equal(t, "kapoj-test", data["hostname"])
	assert.Equal(t, 12.3, data["cpu"].(map[string]any)["usagePercent"])
}
