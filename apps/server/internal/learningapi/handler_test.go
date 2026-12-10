package learningapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/kaptree/kapoj/apps/server/internal/auth"
	"github.com/kaptree/kapoj/apps/server/internal/config"
	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
	"github.com/kaptree/kapoj/apps/server/internal/learning"
	"github.com/kaptree/kapoj/apps/server/internal/problem"
	"github.com/kaptree/kapoj/apps/server/internal/rbac"
	"github.com/kaptree/kapoj/apps/server/internal/router"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
	"github.com/kaptree/kapoj/apps/server/internal/user"
)

const testJWTSecret = "0123456789abcdef0123456789abcdef"

type noopQueue struct{}

func (noopQueue) Enqueue(context.Context, int64) error { return nil }

type fx struct {
	t    *testing.T
	h    http.Handler
	db   *gorm.DB
	rbac *rbac.Service
}

func newFx(t *testing.T) *fx {
	t.Helper()
	g := testutil.PG(t)
	rbacSvc := testutil.SeedRBAC(t, g)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = rdb.Close() })
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	h := router.New(router.Deps{
		DB: g, Redis: rdb, Storage: store, Enqueuer: noopQueue{},
		Learning: learning.NewService(learning.NewRepository(g), learning.WithStorage(store)),
		RBAC:     rbacSvc,
		Config: &config.Config{
			JWTSecret: testJWTSecret, AccessTokenTTL: 15 * time.Minute,
			RefreshTokenTTL: time.Hour, SubmitCooldown: time.Second,
		},
	})
	return &fx{t: t, h: h, db: g, rbac: rbacSvc}
}

func (f *fx) user(username string, role user.Role) int64 {
	f.t.Helper()
	require.NoError(f.t, f.db.Exec(
		`INSERT INTO users (username, nickname, email, password_hash, role, created_at, updated_at)
		 VALUES (?, ?, ?, 'x', ?, now(), now())`,
		username, "昵称-"+username, username+"@example.com", role,
	).Error)
	var id int64
	require.NoError(f.t, f.db.Raw(`SELECT id FROM users WHERE username = ?`, username).Scan(&id).Error)
	return id
}

func (f *fx) token(userID int64, role user.Role) string {
	f.t.Helper()
	testutil.AssignLegacyRole(f.t, f.db, userID, role)
	token, err := auth.NewTokenIssuer(testJWTSecret, 15*time.Minute).
		IssueAccess(&user.User{ID: userID, Role: role})
	require.NoError(f.t, err)
	return token
}

// legacyToken 签发携带旧 role 的 token，但不分配任何 RBAC 角色，用于证明旧
// role 不再授权管理操作。
func (f *fx) legacyToken(userID int64, role user.Role) string {
	f.t.Helper()
	token, err := auth.NewTokenIssuer(testJWTSecret, 15*time.Minute).
		IssueAccess(&user.User{ID: userID, Role: role})
	require.NoError(f.t, err)
	return token
}

// createRole 创建持有给定权限码的自定义角色，供细粒度权限测试使用。
func (f *fx) createRole(code string, perms ...rbac.PermissionCode) {
	f.t.Helper()
	codes := make([]string, len(perms))
	for i, p := range perms {
		codes[i] = string(p)
	}
	_, err := f.rbac.CreateRole(context.Background(), rbac.AuditMeta{ActorID: 1}, rbac.RoleInput{
		Code: code, Name: code, PermissionCodes: codes,
	})
	require.NoError(f.t, err)
}

func (f *fx) do(method, path, token string, body any) (*httptest.ResponseRecorder, map[string]any) {
	f.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(f.t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, req)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, resp
}

func responseData(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	data, ok := resp["data"].(map[string]any)
	require.True(t, ok, "expected data object, got %T", resp["data"])
	return data
}

func pageData(t *testing.T, resp map[string]any) (float64, []any) {
	t.Helper()
	data := responseData(t, resp)
	items, ok := data["items"].([]any)
	require.True(t, ok, "expected data.items array, got %T", data["items"])
	return data["total"].(float64), items
}

func requireCode(t *testing.T, resp map[string]any, code int) {
	t.Helper()
	assert.EqualValues(t, code, resp["code"], resp)
}

func TestLearningPathAPIAuthValidationAndCRUD(t *testing.T) {
	f := newFx(t)
	authorID := f.user("path-author", user.RoleUser)
	otherID := f.user("path-other", user.RoleUser)
	adminID := f.user("path-admin", user.RoleProblemAdmin)
	authorToken := f.token(authorID, user.RoleUser)
	otherToken := f.token(otherID, user.RoleUser)
	adminToken := f.token(adminID, user.RoleProblemAdmin)

	w, resp := f.do(http.MethodGet, "/api/learning-paths", "", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	total, items := pageData(t, resp)
	assert.EqualValues(t, 0, total)
	assert.Empty(t, items)

	w, resp = f.do(http.MethodPost, "/api/learning-paths", "", map[string]any{"title": "游客路线"})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	requireCode(t, resp, 40100)

	w, resp = f.do(http.MethodPost, "/api/learning-paths", authorToken, map[string]any{"title": ""})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	requireCode(t, resp, 40001)

	w, resp = f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "路线", "coverUrl": "ftp://bad"})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	requireCode(t, resp, 40001)

	w, resp = f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "我的路线", "descriptionMd": "描述", "sortOrder": 3})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	created := responseData(t, resp)
	pathID := int64(created["id"].(float64))
	assert.Equal(t, "我的路线", created["title"])
	assert.Equal(t, false, created["isPublic"])
	assert.Equal(t, false, created["isOfficial"])
	assert.Equal(t, true, created["isActive"])
	assert.EqualValues(t, 0, created["nodeCount"])
	assert.EqualValues(t, 0, created["myCompletedCount"])
	assert.Equal(t, "path-author", created["author"].(map[string]any)["username"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 0, total, "私有路线不出现在公开列表")
	assert.Empty(t, items)

	pathURL := "/api/learning-paths/" + itoa(pathID)
	w, resp = f.do(http.MethodGet, pathURL, "", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodGet, pathURL, otherToken, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodPut, pathURL, otherToken, map[string]any{"title": "他人修改"})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodPut, pathURL, authorToken, map[string]any{"title": "改名"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "改名", responseData(t, resp)["title"])

	w, resp = f.do(http.MethodPut, pathURL, authorToken,
		map[string]any{"title": "改名", "isOfficial": true})
	assert.Equal(t, http.StatusForbidden, w.Code)
	requireCode(t, resp, 40300)

	w, resp = f.do(http.MethodPut, pathURL, authorToken,
		map[string]any{"title": "改名", "isActive": false})
	assert.Equal(t, http.StatusForbidden, w.Code)
	requireCode(t, resp, 40300)

	w, resp = f.do(http.MethodPut, pathURL, authorToken,
		map[string]any{"title": "改名", "isPublic": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, true, responseData(t, resp)["isPublic"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, "path-author", items[0].(map[string]any)["author"].(map[string]any)["username"])

	w, _ = f.do(http.MethodGet, pathURL, "", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	w, resp = f.do(http.MethodDelete, pathURL, otherToken, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodDelete, pathURL, authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, true, responseData(t, resp)["deleted"])

	w, resp = f.do(http.MethodGet, pathURL, "", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodGet, pathURL, adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, false, responseData(t, resp)["isActive"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, false, items[0].(map[string]any)["isActive"])

	w, resp = f.do(http.MethodPut, pathURL, adminToken,
		map[string]any{"title": "改名", "isActive": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, true, responseData(t, resp)["isActive"])

	w, resp = f.do(http.MethodDelete, "/api/learning-paths/999999", adminToken, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodGet, "/api/learning-paths/not-a-number", "", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)
}

func TestLearningPathAPIOfficialPermissions(t *testing.T) {
	f := newFx(t)
	authorID := f.user("official-author", user.RoleUser)
	adminID := f.user("official-admin", user.RoleProblemAdmin)
	authorToken := f.token(authorID, user.RoleUser)
	adminToken := f.token(adminID, user.RoleProblemAdmin)

	w, resp := f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "冒充官方", "isOfficial": true})
	assert.Equal(t, http.StatusForbidden, w.Code)
	requireCode(t, resp, 40300)

	w, resp = f.do(http.MethodPost, "/api/learning-paths", adminToken,
		map[string]any{"title": "官方路线", "isOfficial": true, "isPublic": false})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	created := responseData(t, resp)
	pathID := int64(created["id"].(float64))
	assert.Equal(t, true, created["isOfficial"])
	assert.Equal(t, true, created["isPublic"])
	assert.Equal(t, true, created["isActive"])

	pathURL := "/api/learning-paths/" + itoa(pathID)
	w, resp = f.do(http.MethodGet, pathURL, "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, true, responseData(t, resp)["isOfficial"])

	w, resp = f.do(http.MethodPut, pathURL, adminToken, map[string]any{"title": "官方路线2"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	updated := responseData(t, resp)
	assert.Equal(t, true, updated["isOfficial"])
	assert.Equal(t, true, updated["isPublic"])
	assert.Equal(t, true, updated["isActive"])

	w, resp = f.do(http.MethodPut, pathURL, adminToken,
		map[string]any{"title": "官方路线2", "isOfficial": false})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	requireCode(t, resp, 40001)

	w, resp = f.do(http.MethodPut, pathURL, authorToken, map[string]any{"title": "篡改官方"})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodDelete, pathURL, authorToken, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, _ = f.do(http.MethodDelete, pathURL, adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, _ := pageData(t, resp)
	assert.EqualValues(t, 0, total, "inactive 路线只在管理员列表中")

	w, resp = f.do(http.MethodPut, pathURL, adminToken,
		map[string]any{"title": "官方路线2", "isActive": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, true, responseData(t, resp)["isActive"])

	w, resp = f.do(http.MethodPost, "/api/learning-paths", adminToken,
		map[string]any{"title": "管理员下架路线", "isActive": false})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, false, responseData(t, resp)["isActive"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, _ = pageData(t, resp)
	assert.EqualValues(t, 1, total, "inactive 不进入公开列表")

	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items := pageData(t, resp)
	assert.EqualValues(t, 2, total)
	assert.Len(t, items, 2)
}

func TestLearningPathAPIListFilters(t *testing.T) {
	f := newFx(t)
	authorID := f.user("filter-author", user.RoleUser)
	otherID := f.user("filter-other", user.RoleUser)
	adminID := f.user("filter-admin", user.RoleProblemAdmin)
	authorToken := f.token(authorID, user.RoleUser)
	otherToken := f.token(otherID, user.RoleUser)
	adminToken := f.token(adminID, user.RoleProblemAdmin)

	create := func(token string, body map[string]any) int64 {
		w, resp := f.do(http.MethodPost, "/api/learning-paths", token, body)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		return int64(responseData(t, resp)["id"].(float64))
	}
	officialB := create(adminToken, map[string]any{"title": "官方B", "isOfficial": true, "sortOrder": 1})
	officialA := create(adminToken, map[string]any{"title": "官方A", "isOfficial": true, "sortOrder": 2})
	public := create(authorToken, map[string]any{"title": "公开自定义", "isPublic": true})
	private := create(authorToken, map[string]any{"title": "作者私有"})
	otherPrivate := create(otherToken, map[string]any{"title": "他人私有"})

	node := &learning.LearningPathNode{
		PathID: public, Title: "节点1", ProblemIDs: dbtypes.List[int64]{}, RequiredCount: 1,
	}
	require.NoError(t, f.db.Create(node).Error)
	require.NoError(t, f.db.Create(&learning.LearningPathNode{
		PathID: public, Title: "节点2", ProblemIDs: dbtypes.List[int64]{}, RequiredCount: 1,
	}).Error)
	require.NoError(t, f.db.Create(&learning.UserLearningProgress{
		UserID: authorID, PathID: public, NodeID: node.ID,
		Status: learning.ProgressCompleted, SolvedCount: 1, UpdatedAt: time.Now(),
	}).Error)

	w, resp := f.do(http.MethodGet, "/api/learning-paths", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items := pageData(t, resp)
	assert.EqualValues(t, 3, total)
	assert.Equal(t, []float64{float64(officialB), float64(officialA), float64(public)}, itemIDs(items))
	assert.EqualValues(t, 2, items[2].(map[string]any)["nodeCount"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths", authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 4, total)
	assert.EqualValues(t, 1, items[2].(map[string]any)["myCompletedCount"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths?mine=true", authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 2, total)
	assert.Equal(t, []float64{float64(public), float64(private)}, itemIDs(items))

	w, resp = f.do(http.MethodGet, "/api/learning-paths?mine=true", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, _ = pageData(t, resp)
	assert.EqualValues(t, 0, total)

	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, _ = pageData(t, resp)
	assert.EqualValues(t, 4, total, "非管理员 includeInactive 被忽略")

	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 5, total)
	assert.Equal(t, []float64{
		float64(officialB), float64(officialA), float64(public), float64(private), float64(otherPrivate),
	}, itemIDs(items))

	w, _ = f.do(http.MethodDelete, "/api/learning-paths/"+itoa(private), authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w, resp = f.do(http.MethodGet, "/api/learning-paths?mine=true", authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, []float64{float64(public)}, itemIDs(items))

	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 5, total)
	assert.Equal(t, false, items[3].(map[string]any)["isActive"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths?mine=true&includeInactive=true", adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, items = pageData(t, resp)
	assert.EqualValues(t, 2, total)
	assert.Equal(t, []float64{float64(officialB), float64(officialA)}, itemIDs(items))
}

func itemIDs(items []any) []float64 {
	out := make([]float64, len(items))
	for i, item := range items {
		out[i] = item.(map[string]any)["id"].(float64)
	}
	return out
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestLearningPathPurchaseRecommendAndFilters(t *testing.T) {
	f := newFx(t)
	author := f.user("paid-author", user.RoleUser)
	buyer := f.user("paid-buyer", user.RoleUser)
	authorToken := f.token(author, user.RoleUser)
	buyerToken := f.token(buyer, user.RoleUser)

	var problemID int64
	require.NoError(t, f.db.Raw(
		`INSERT INTO problems (title, slug, statement_md, type, difficulty, time_limit_ms, memory_limit_mb, is_public, created_by, created_at, updated_at)
		 VALUES ('付费题', 'paid-problem', '题干', 'objective', 1, 1000, 256, false, ?, now(), now()) RETURNING id`,
		author,
	).Scan(&problemID).Error)

	w, resp := f.do(http.MethodPost, "/api/learning-paths", authorToken, map[string]any{
		"title": "付费路线", "isPublic": true, "priceCoins": 40,
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	pathID := int64(responseData(t, resp)["id"].(float64))
	path := "/api/learning-paths/" + strconv.FormatInt(pathID, 10)

	w, _ = f.do(http.MethodPost, path+"/nodes", authorToken, map[string]any{
		"title": "节点", "problemIds": []int64{problemID},
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w, resp = f.do(http.MethodGet, path+"/tree", "", nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, true, responseData(t, resp)["locked"])
	assert.Empty(t, responseData(t, resp)["nodes"])

	require.NoError(t, f.db.Exec(`UPDATE users SET coins = 100 WHERE id = ?`, buyer).Error)
	w, resp = f.do(http.MethodPost, path+"/purchase", buyerToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.EqualValues(t, 60, responseData(t, resp)["coins"])
	assert.Equal(t, true, responseData(t, resp)["path"].(map[string]any)["purchased"])

	w, resp = f.do(http.MethodPost, path+"/recommend", buyerToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.EqualValues(t, 1, responseData(t, resp)["recommendCount"])

	w, resp = f.do(http.MethodGet, "/api/learning-paths?keyword=%E4%BB%98%E8%B4%B9&scope=custom&page=1&page_size=10", buyerToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	page := responseData(t, resp)
	assert.EqualValues(t, 1, page["total"])
	item := page["items"].([]any)[0].(map[string]any)
	assert.EqualValues(t, 40, item["priceCoins"])
	assert.Equal(t, true, item["purchased"], "the buyer sees purchased=true")

	w, _ = f.do(http.MethodGet, "/api/learning-paths?createdFrom=not-a-date", "", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	w, _ = f.do(http.MethodGet, "/api/learning-paths?scope=bogus", "", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLearningPathAPINodesAndTree(t *testing.T) {
	f := newFx(t)
	authorID := f.user("node-author", user.RoleUser)
	otherID := f.user("node-other", user.RoleUser)
	adminID := f.user("node-admin", user.RoleProblemAdmin)
	authorToken := f.token(authorID, user.RoleUser)
	otherToken := f.token(otherID, user.RoleUser)
	adminToken := f.token(adminID, user.RoleProblemAdmin)

	addProblem := func(slug string, public bool) *problem.Problem {
		t.Helper()
		p := &problem.Problem{
			Title: "题目-" + slug, Slug: slug, StatementMD: "题干",
			Type: problem.TypeTraditional, Difficulty: 2,
			TimeLimitMS: 1000, MemoryLimitMB: 256, IsPublic: public,
		}
		require.NoError(t, f.db.Create(p).Error)
		return p
	}
	pub := addProblem("api-node-pub", true)
	hidden := addProblem("api-node-hidden", false)

	w, resp := f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "API 节点路线"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	pathID := int64(responseData(t, resp)["id"].(float64))
	pathURL := "/api/learning-paths/" + itoa(pathID)
	nodesURL := pathURL + "/nodes"

	w, resp = f.do(http.MethodPost, nodesURL, "", map[string]any{"title": "游客节点"})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	requireCode(t, resp, 40100)

	w, resp = f.do(http.MethodPost, nodesURL, otherToken, map[string]any{"title": "他人节点"})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodPost, nodesURL, authorToken,
		map[string]any{"title": "", "problemIds": []int64{pub.ID}})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	requireCode(t, resp, 40001)

	w, resp = f.do(http.MethodPost, nodesURL, authorToken,
		map[string]any{"title": "私有题节点", "problemIds": []int64{hidden.ID}})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	requireCode(t, resp, 40001)

	w, resp = f.do(http.MethodPost, nodesURL, authorToken, map[string]any{
		"title": "根节点", "descriptionMd": "根描述",
		"problemIds": []int64{pub.ID}, "sortOrder": 2,
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	root := responseData(t, resp)
	rootID := int64(root["id"].(float64))
	assert.Equal(t, "根节点", root["title"])
	assert.Nil(t, root["parentId"])
	assert.EqualValues(t, 1, root["requiredCount"])
	assert.EqualValues(t, 0, root["solvedCount"])
	assert.Equal(t, learning.ProgressActive, root["status"])
	problems := root["problems"].([]any)
	require.Len(t, problems, 1)
	summary := problems[0].(map[string]any)
	assert.Len(t, summary, 7, "树返回 problemId/title/slug/difficulty/solved/createdBy/isPublic")
	assert.EqualValues(t, pub.ID, summary["problemId"])
	assert.Equal(t, "题目-api-node-pub", summary["title"])
	assert.Equal(t, "api-node-pub", summary["slug"])
	assert.EqualValues(t, 2, summary["difficulty"])
	assert.Equal(t, false, summary["solved"], "写节点响应不含题目级 solved")

	w, resp = f.do(http.MethodPost, nodesURL, authorToken, map[string]any{
		"title": "子节点", "parentId": rootID, "problemIds": []int64{pub.ID},
		"requiredCount": 1,
	})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	child := responseData(t, resp)
	childID := int64(child["id"].(float64))
	assert.Equal(t, learning.ProgressLocked, child["status"])
	assert.EqualValues(t, rootID, child["parentId"])

	// 私有路线游客不可见。
	w, resp = f.do(http.MethodGet, pathURL+"/tree", "", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, _ = f.do(http.MethodPut, pathURL, authorToken,
		map[string]any{"title": "API 节点路线", "isPublic": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w, resp = f.do(http.MethodGet, pathURL+"/tree", "", nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	tree := responseData(t, resp)
	assert.Equal(t, "API 节点路线", tree["path"].(map[string]any)["title"])
	rootNodes := tree["nodes"].([]any)
	require.Len(t, rootNodes, 1)
	rootNode := rootNodes[0].(map[string]any)
	assert.Equal(t, "根节点", rootNode["title"])
	assert.Equal(t, learning.ProgressActive, rootNode["status"])
	rootProblems := rootNode["problems"].([]any)
	require.Len(t, rootProblems, 1)
	assert.Equal(t, false, rootProblems[0].(map[string]any)["solved"], "游客读取公开树时题目 solved 恒为 false")
	children := rootNode["children"].([]any)
	require.Len(t, children, 1)
	assert.Equal(t, "子节点", children[0].(map[string]any)["title"])
	assert.Equal(t, learning.ProgressLocked, children[0].(map[string]any)["status"])

	w, resp = f.do(http.MethodPut, nodesURL+"/"+itoa(childID), authorToken,
		map[string]any{"title": "改名子节点", "parentId": rootID, "problemIds": []int64{pub.ID}})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "改名子节点", responseData(t, resp)["title"])

	w, resp = f.do(http.MethodPut, nodesURL+"/"+itoa(childID), otherToken,
		map[string]any{"title": "他人改名", "problemIds": []int64{pub.ID}})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodDelete, nodesURL+"/"+itoa(rootID), authorToken, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	requireCode(t, resp, 40001)

	// 节点 id 必须属于 URL 中的路线。
	otherPath := func() int64 {
		w, resp := f.do(http.MethodPost, "/api/learning-paths", authorToken,
			map[string]any{"title": "另一条路线"})
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		return int64(responseData(t, resp)["id"].(float64))
	}()
	w, resp = f.do(http.MethodPut,
		"/api/learning-paths/"+itoa(otherPath)+"/nodes/"+itoa(childID), authorToken,
		map[string]any{"title": "跨路线", "problemIds": []int64{pub.ID}})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodDelete, nodesURL+"/"+itoa(childID), authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, true, responseData(t, resp)["deleted"])
	w, _ = f.do(http.MethodDelete, nodesURL+"/"+itoa(rootID), authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// 官方路线只有管理员可以写节点。
	w, resp = f.do(http.MethodPost, "/api/learning-paths", adminToken,
		map[string]any{"title": "API 官方路线", "isOfficial": true})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	officialURL := "/api/learning-paths/" + itoa(int64(responseData(t, resp)["id"].(float64)))
	w, resp = f.do(http.MethodPost, officialURL+"/nodes", authorToken,
		map[string]any{"title": "作者写官方", "problemIds": []int64{pub.ID}})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)
	w, _ = f.do(http.MethodPost, officialURL+"/nodes", adminToken,
		map[string]any{"title": "官方节点", "problemIds": []int64{pub.ID}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	// inactive 路线只有管理员可以写节点。
	w, resp = f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "API 下架路线"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	inactiveURL := "/api/learning-paths/" + itoa(int64(responseData(t, resp)["id"].(float64)))
	w, _ = f.do(http.MethodDelete, inactiveURL, authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	w, resp = f.do(http.MethodPost, inactiveURL+"/nodes", authorToken,
		map[string]any{"title": "作者写下架", "problemIds": []int64{pub.ID}})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)
	w, _ = f.do(http.MethodPost, inactiveURL+"/nodes", adminToken,
		map[string]any{"title": "管理员写下架", "problemIds": []int64{pub.ID}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w, resp = f.do(http.MethodGet, "/api/learning-paths/999999/tree", "", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)

	w, resp = f.do(http.MethodPut, nodesURL+"/not-a-number", authorToken,
		map[string]any{"title": "非法 id", "problemIds": []int64{pub.ID}})
	assert.Equal(t, http.StatusNotFound, w.Code)
	requireCode(t, resp, 40400)
}

func addTestProblem(f *fx, slug string, public bool) *problem.Problem {
	f.t.Helper()
	p := &problem.Problem{
		Title: "题目-" + slug, Slug: slug, StatementMD: "题干",
		Type: problem.TypeTraditional, Difficulty: 1,
		TimeLimitMS: 1000, MemoryLimitMB: 256, IsPublic: public,
	}
	require.NoError(f.t, f.db.Create(p).Error)
	return p
}

func addTestNode(f *fx, pathID int64, problemIDs ...int64) *learning.LearningPathNode {
	f.t.Helper()
	n := &learning.LearningPathNode{
		PathID: pathID, Title: "节点", ProblemIDs: dbtypes.List[int64](problemIDs),
		SortOrder: 0, RequiredCount: 1,
	}
	require.NoError(f.t, f.db.Create(n).Error)
	return n
}

func TestLearningPathViewerPermissions(t *testing.T) {
	f := newFx(t)

	// content_admin（official.manage + admin.read）。
	adminID := f.user("vp-admin", user.RoleProblemAdmin)
	adminToken := f.token(adminID, user.RoleProblemAdmin)

	// admin.read-only（仅 learning_path.admin.read）。
	f.createRole("learning_read_only", rbac.PermLearningPathAdminRead)
	readID := f.user("vp-read", user.RoleUser)
	testutil.AssignRole(t, f.db, readID, "learning_read_only")
	readToken := f.token(readID, user.RoleUser)

	authorID := f.user("vp-author", user.RoleUser)
	authorToken := f.token(authorID, user.RoleUser)
	otherID := f.user("vp-other", user.RoleUser)
	otherToken := f.token(otherID, user.RoleUser)

	// content_admin 创建官方路线并管理任意路线。
	w, resp := f.do(http.MethodPost, "/api/learning-paths", adminToken,
		map[string]any{"title": "官方路线", "isOfficial": true})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	officialID := int64(responseData(t, resp)["id"].(float64))

	w, resp = f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "作者自定义"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	customID := int64(responseData(t, resp)["id"].(float64))

	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(customID), adminToken,
		map[string]any{"title": "管理员改名"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// admin.read-only 可读（includeInactive/详情/tree 200）。
	w, _ = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", readToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	w, _ = f.do(http.MethodGet, "/api/learning-paths/"+itoa(customID), readToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	w, _ = f.do(http.MethodGet, "/api/learning-paths/"+itoa(customID)+"/tree", readToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// admin.read-only 不能写：创建官方 403，更新/删除/写节点 404。
	w, _ = f.do(http.MethodPost, "/api/learning-paths", readToken,
		map[string]any{"title": "冒充官方", "isOfficial": true})
	assert.Equal(t, http.StatusForbidden, w.Code)
	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(customID), readToken,
		map[string]any{"title": "只读改名"})
	assert.Equal(t, http.StatusNotFound, w.Code)
	w, _ = f.do(http.MethodDelete, "/api/learning-paths/"+itoa(customID), readToken, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
	w, _ = f.do(http.MethodPost, "/api/learning-paths/"+itoa(customID)+"/nodes", readToken,
		map[string]any{"title": "只读节点"})
	assert.Equal(t, http.StatusNotFound, w.Code)

	// 普通作者：自己的自定义路线 CRUD 成功。
	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(customID), authorToken,
		map[string]any{"title": "作者改名"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// 普通作者不能创建官方路线（403），不能管理官方路线（非作者 404），
	// 不能管理他人路线（404）。
	w, _ = f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "作者冒充官方", "isOfficial": true})
	assert.Equal(t, http.StatusForbidden, w.Code)
	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(officialID), authorToken,
		map[string]any{"title": "作者改官方"})
	assert.Equal(t, http.StatusNotFound, w.Code)
	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(customID), otherToken,
		map[string]any{"title": "他人改"})
	assert.Equal(t, http.StatusNotFound, w.Code)

	// 旧 role 不再授权：problem_admin token 但未分配 RBAC 角色 → 无管理能力。
	legacyAdminID := f.user("vp-legacy-admin", user.RoleProblemAdmin)
	legacyAdminToken := f.legacyToken(legacyAdminID, user.RoleProblemAdmin)
	w, _ = f.do(http.MethodPost, "/api/learning-paths", legacyAdminToken,
		map[string]any{"title": "旧角色冒充官方", "isOfficial": true})
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestLearningPathInactiveVisibility(t *testing.T) {
	f := newFx(t)
	authorID := f.user("iv-author", user.RoleUser)
	authorToken := f.token(authorID, user.RoleUser)
	adminID := f.user("iv-admin", user.RoleProblemAdmin)
	adminToken := f.token(adminID, user.RoleProblemAdmin)

	f.createRole("learning_read_only", rbac.PermLearningPathAdminRead)
	readID := f.user("iv-read", user.RoleUser)
	testutil.AssignRole(t, f.db, readID, "learning_read_only")
	readToken := f.token(readID, user.RoleUser)

	// 作者创建自定义路线并下架；管理员创建官方路线并下架。
	w, resp := f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "下架自定义"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	customID := int64(responseData(t, resp)["id"].(float64))
	w, _ = f.do(http.MethodDelete, "/api/learning-paths/"+itoa(customID), authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w, resp = f.do(http.MethodPost, "/api/learning-paths", adminToken,
		map[string]any{"title": "下架官方", "isOfficial": true})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	officialID := int64(responseData(t, resp)["id"].(float64))
	w, _ = f.do(http.MethodDelete, "/api/learning-paths/"+itoa(officialID), adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// 无权限（作者）看不到 inactive。
	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, _ := pageData(t, resp)
	assert.EqualValues(t, 0, total)

	// admin.read 可列/查 inactive。
	w, resp = f.do(http.MethodGet, "/api/learning-paths?includeInactive=true", readToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	total, _ = pageData(t, resp)
	assert.EqualValues(t, 2, total)
	w, _ = f.do(http.MethodGet, "/api/learning-paths/"+itoa(officialID), readToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// official.manage 可按 id 查 inactive 官方路线。
	w, _ = f.do(http.MethodGet, "/api/learning-paths/"+itoa(officialID), adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestLearningPathTreeUsesAdminRead(t *testing.T) {
	f := newFx(t)
	authorID := f.user("tree-author", user.RoleUser)
	authorToken := f.token(authorID, user.RoleUser)
	otherID := f.user("tree-other", user.RoleUser)
	otherToken := f.token(otherID, user.RoleUser)

	f.createRole("learning_read_only", rbac.PermLearningPathAdminRead)
	readID := f.user("tree-read", user.RoleUser)
	testutil.AssignRole(t, f.db, readID, "learning_read_only")
	readToken := f.token(readID, user.RoleUser)

	pub := addTestProblem(f, "tree-admin-read-pub", true)
	hidden := addTestProblem(f, "tree-admin-read-hidden", false)

	w, resp := f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "树路线", "isPublic": true})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	pathID := int64(responseData(t, resp)["id"].(float64))

	// 节点引用公开题、已下线题与不存在的题目，验证完整 ID 仅对授权查看者暴露。
	addTestNode(f, pathID, pub.ID, hidden.ID, 999999)

	nodeProblemIDs := func(token string) []any {
		f.t.Helper()
		w, resp := f.do(http.MethodGet, "/api/learning-paths/"+itoa(pathID)+"/tree", token, nil)
		require.Equal(f.t, http.StatusOK, w.Code, w.Body.String())
		nodes := responseData(f.t, resp)["nodes"].([]any)
		require.Len(f.t, nodes, 1)
		return nodes[0].(map[string]any)["problemIds"].([]any)
	}

	// 普通非作者能看到存在的隐藏题 ID，但看不到缺失 ID。
	assert.Equal(t, []any{float64(pub.ID), float64(hidden.ID)}, nodeProblemIDs(otherToken))
	// 作者看到完整 ID。
	assert.Equal(t, []any{float64(pub.ID), float64(hidden.ID), float64(999999)}, nodeProblemIDs(authorToken))
	// admin.read（无 official.manage）也看到完整 ID。
	assert.Equal(t, []any{float64(pub.ID), float64(hidden.ID), float64(999999)}, nodeProblemIDs(readToken))
}

func TestLearningPathWritesAudit(t *testing.T) {
	f := newFx(t)
	adminID := f.user("audit-admin", user.RoleProblemAdmin)
	adminToken := f.token(adminID, user.RoleProblemAdmin)
	authorID := f.user("audit-author", user.RoleUser)
	authorToken := f.token(authorID, user.RoleUser)

	auditCount := func() int64 {
		f.t.Helper()
		var c int64
		require.NoError(f.t, f.db.Model(&rbac.AdminAuditLog{}).
			Where("action = ? AND target_type = ?",
				string(rbac.PermLearningPathOfficialManage), "learning_path").Count(&c).Error)
		return c
	}

	// official.manage 创建官方路线 → 审计。
	w, resp := f.do(http.MethodPost, "/api/learning-paths", adminToken,
		map[string]any{"title": "审计官方", "isOfficial": true})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	officialID := int64(responseData(t, resp)["id"].(float64))
	assert.Equal(t, int64(1), auditCount())

	// 更新 → 审计。
	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(officialID), adminToken,
		map[string]any{"title": "审计官方2"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, int64(2), auditCount())

	// 写节点 → 审计。
	pub := addTestProblem(f, "audit-node-pub", true)
	w, _ = f.do(http.MethodPost, "/api/learning-paths/"+itoa(officialID)+"/nodes", adminToken,
		map[string]any{"title": "审计节点", "problemIds": []int64{pub.ID}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, int64(3), auditCount())

	// 删除 → 审计。
	w, _ = f.do(http.MethodDelete, "/api/learning-paths/"+itoa(officialID), adminToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, int64(4), auditCount())

	// 普通作者写自己的自定义路线 → 不写管理审计。
	before := auditCount()
	w, resp = f.do(http.MethodPost, "/api/learning-paths", authorToken,
		map[string]any{"title": "作者自定义"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	customID := int64(responseData(t, resp)["id"].(float64))
	assert.Equal(t, before, auditCount())

	w, _ = f.do(http.MethodPut, "/api/learning-paths/"+itoa(customID), authorToken,
		map[string]any{"title": "作者改名"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	w, _ = f.do(http.MethodDelete, "/api/learning-paths/"+itoa(customID), authorToken, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, before, auditCount())
}

func TestLearningPathHideProblemsHTTP(t *testing.T) {
	f := newFx(t)
	authorID := f.user("hide-author", user.RoleUser)
	token := f.token(authorID, user.RoleUser)

	p := &problem.Problem{
		Title: "隐藏题", Slug: "hide-problem", StatementMD: "题干",
		Type: problem.TypeTraditional, Difficulty: 1,
		TimeLimitMS: 1000, MemoryLimitMB: 256, IsPublic: true, CreatedBy: authorID,
	}
	require.NoError(t, f.db.Create(p).Error)

	w, resp := f.do(http.MethodPost, "/api/learning-paths", token, map[string]any{"title": "隐藏路线"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	pathID := int64(responseData(t, resp)["id"].(float64))

	w, _ = f.do(http.MethodPost, "/api/learning-paths/"+strconv.FormatInt(pathID, 10)+"/nodes", token,
		map[string]any{"title": "节点", "problemIds": []int64{p.ID}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w, resp = f.do(http.MethodPost, "/api/learning-paths/"+strconv.FormatInt(pathID, 10)+"/hide-problems", token, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.EqualValues(t, 1, resp["data"].(map[string]any)["hiddenCount"])

	var stored problem.Problem
	require.NoError(t, f.db.First(&stored, p.ID).Error)
	assert.False(t, stored.IsPublic)
}
