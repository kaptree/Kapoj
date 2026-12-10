# 学习路线编辑、隐藏、后台排序与封面上传 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 让学习路线免费/付费都允许选择公开题，提供路线级一键隐藏，把路线与节点排序移到后台，并让封面支持外链与上传。

**Architecture:** 后端放宽学习路线题目可见性限制，新增路线级隐藏接口与封面资源接口；前端编辑页移除排序 UI，题目选择按公开题/管理员隐藏题区分，隐藏与封面通过独立 API 管理；后台管理页新增路线排序和节点排序弹窗。

**Tech Stack:** Go + Gin + GORM + PostgreSQL；Vue 3 + PrimeVue 4 + Pinia + Vue Router；OpenAPI 生成 TypeScript 类型；现有 storage.Storage 图片链路。

**Spec:** `docs/superpowers/specs/2026-12-10-learning-path-editing-design.md`

## Global Constraints

- 一键隐藏作用于整条路线；默认不隐藏；只有路线所有题目都存在且 `created_by=当前用户` 时才允许。
- 隐藏只设置 `problems.is_public=false`；题目仍按学习路线权限展示，不从路线移除。
- 免费/付费路线都允许引用公开题；付费路线可以包含公开题并设置金币。
- 普通作者只能从搜索下拉选择公开题；已有隐藏题保留在编辑表单中，可移除但不能重新添加。
- 管理员可以引用隐藏题；普通作者不能引用他人的隐藏题。
- 作者编辑页不得出现路线排序、节点排序、节点上移/下移；后台提供路线排序和节点排序弹窗。
- 封面：外链使用 `cover_url`；上传使用 `cover_key/cover_content_type`；上传优先展示；最大 2 MiB，PNG/JPEG/WebP/GIF。
- 不新增权限；后台排序使用 `learning_path.official.manage`，路线编辑继续使用作者/管理员权限。

## Review Focus

- 付费路线包含公开题后，题库直接访问与路线购买的关系不能被误判为安全回归。测试见 Task 1。
- 隐藏题在免费路线/付费未购买路线中的可见性必须分别正确。测试见 Task 1。
- 一键隐藏必须严格校验每个题目的 `created_by`，不能通过构造请求隐藏他人题目。测试见 Task 2。
- 作者编辑页移除排序后，后台路线排序与节点排序仍必须可用且不改变普通作者权限。测试见 Task 7。
- 封面外链与上传同时存在时，展示优先级、替换清理、删除回退必须正确。测试见 Task 3/8。

---

### Task 1: 后端题目可见性、树展示与付费限制

**Files:**
- Modify: `apps/server/internal/learning/dto.go`
- Modify: `apps/server/internal/learning/repository.go`
- Modify: `apps/server/internal/learning/node_service.go`
- Modify: `apps/server/internal/learning/path_service.go`
- Modify: `apps/server/internal/problem/service.go`
- Test: `apps/server/internal/learning/node_service_test.go`
- Test: `apps/server/internal/learning/tree_test.go`
- Test: `apps/server/internal/learning/path_service_test.go`
- Test: `apps/server/internal/problem/service_test.go`

**Interfaces:**
- Produces: `ProblemSummary.CreatedBy int64`, `ProblemSummary.IsPublic bool`; `ProblemState.CreatedBy int64`
- Produces: `validateNodeProblems(ctx, v Viewer, ids []int64) error`
- Consumes: existing `Repository.ProblemStates`, `ProblemSummaries`, `Service.Tree`, `UpdatePath`.

- [ ] **Step 1: 写失败测试**

在 `node_service_test.go` 增加：
- 免费路线可引用公开题；
- 付费路线可引用公开题；
- 作者可引用自己的隐藏题；
- 普通作者引用他人隐藏题返回 40001；
- 管理员可引用隐藏题。

在 `tree_test.go` 增加：
- 免费路线访问者能看到隐藏题摘要（`Problems` 非空，`createdBy/isPublic` 正确）；
- 付费未购买仍 `locked` 且 `Nodes` 为空。

在 `path_service_test.go` 增加：
- `PriceCoins > 0` 时路线包含公开题可保存；
- 隐藏题在路线中仍可通过树读取。

在 `problem/service_test.go` 更新/删除「付费路线题目不能公开」的旧断言。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test -p 1 ./internal/learning ./internal/problem -run 'Test.*(Visibility|Paid|Tree|Node)' -v`

Expected: FAIL，旧限制拒绝公开题/隐藏题摘要缺失。

- [ ] **Step 3: 扩展 DTO 与仓储**

`ProblemSummary` 增加：
```go
CreatedBy int64 `json:"createdBy"`
IsPublic  bool  `json:"isPublic"`
```
`ProblemState` 增加 `CreatedBy int64`；`ProblemStates` SQL 选择 `created_by`。
`ProblemSummaries` 总是返回存在题目（不按 is_public 过滤）——调用方通过 `CanAccessPath` 控制路线访问。

- [ ] **Step 4: 放宽节点校验**

把 `validateNodeProblems(ctx, paid bool, ids)` 改为 `validateNodeProblems(ctx, v Viewer, ids)`：
- 题目不存在 → `题目不存在`；
- `state.IsPublic` → 允许；
- `!state.IsPublic && state.CreatedBy == v.UserID` → 允许；
- `!state.IsPublic && v.CanManageOfficial` → 允许；
- 其他 → `题目不存在或不可用`。
`CreateNode` / `UpdateNode` 传 `v`。

- [ ] **Step 5: 放宽路线与树**

- `Tree` 在通过 `CanAccessPath` 后调用 `ProblemSummaries(ctx, ids, true)`。
- 删除 `validatePathPaidProblems` 及其调用。
- `validatePathProblemsPublic` 改为只检查题目是否存在，不检查 `is_public`；相应仓储查询只统计 `p.id IS NULL`。
- `problem/service.go` 删除 `IsProblemInPaidPath` 接口及 update 中「题目被付费学习路线引用，不能公开」的检查；更新测试。

- [ ] **Step 6: 运行测试确认通过**

Run: `cd apps/server && go test -p 1 ./internal/learning ./internal/problem`

Expected: PASS。

- [ ] **Step 7: 提交**

```bash
git add apps/server/internal/learning apps/server/internal/problem/service.go apps/server/internal/problem/service_test.go
git commit -m "feat(learning): relax path problem visibility rules"
```

---

### Task 2: 路线级一键隐藏接口

**Files:**
- Modify: `apps/server/internal/learning/repository.go`
- Modify: `apps/server/internal/learning/path_service.go`（或新建 `hide_service.go`）
- Modify: `apps/server/internal/learningapi/handler.go`
- Test: `apps/server/internal/learning/path_service_test.go`
- Test: `apps/server/internal/learningapi/handler_test.go`

**Interfaces:**
- Produces: `func (s *Service) HidePathProblems(ctx context.Context, v Viewer, pathID int64) (int64, error)`
- Produces: `func (r *Repository) HideProblems(ctx context.Context, ownerID int64, ids []int64) (int64, error)`
- Produces: `POST /api/learning-paths/:id/hide-problems` → `{ "hiddenCount": number }`

- [ ] **Step 1: 写失败测试**

`path_service_test.go`：
- 路线全部自有公开题 → `hiddenCount=N`，数据库中题目 `is_public=false`；
- 包含他人题目 → 40001，题目不改变；
- 重复隐藏 → `0`；
- 不存在题目 → 40001；
- 隐藏后 `Tree` 仍返回这些题目摘要。

`handler_test.go`：
- 作者调用成功、普通用户 403/404、游客 401；
- 审计摘要写入。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test -p 1 ./internal/learning ./internal/learningapi -run 'Test.*Hide' -v`

Expected: FAIL，方法/路由不存在。

- [ ] **Step 3: 实现服务与仓储**

`HidePathProblems`：
1. `writablePath`；
2. `ListNodes`，`uniqueProblemIDs`；
3. 无题目返回 0；
4. `ProblemStates`，任一缺失 → `题目不存在`；
5. 任一 `CreatedBy != v.UserID` → `路线包含他人创建的题目，无法一键隐藏`；
6. `repo.HideProblems(ctx, v.UserID, ids)`。

`HideProblems` SQL：
```sql
UPDATE problems
SET is_public = false, updated_at = now()
WHERE id IN ? AND created_by = ? AND is_public = true
```
返回 RowsAffected。

- [ ] **Step 4: 注册路由与 handler**

`POST /learning-paths/:id/hide-problems`，挂 `RequireAuth`、`LoadAccess`，返回 `httpx.OK(c, gin.H{"hiddenCount": n})`，审计摘要「一键隐藏学习路线题目」。

- [ ] **Step 5: 运行测试确认通过**

Run: `cd apps/server && go test -p 1 ./internal/learning ./internal/learningapi`

Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add apps/server/internal/learning apps/server/internal/learningapi
git commit -m "feat(learning): add path-level problem hiding"
```

---

### Task 3: 学习路线封面上传后端

**Files:**
- Create: `apps/server/migrations/0009_learning_path_cover_upload.up.sql`
- Create: `apps/server/migrations/0009_learning_path_cover_upload.down.sql`
- Modify: `apps/server/internal/learning/model.go`
- Modify: `apps/server/internal/learning/dto.go`
- Modify: `apps/server/internal/learning/repository.go`
- Modify: `apps/server/internal/learning/path_service.go`
- Create: `apps/server/internal/learning/cover_service.go`
- Modify: `apps/server/internal/learningapi/handler.go`
- Modify: `apps/server/internal/router/router.go`
- Test: `apps/server/internal/learning/cover_service_test.go`
- Test: `apps/server/internal/learningapi/handler_test.go`

**Interfaces:**
- Produces: `LearningPath.CoverKey`, `CoverContentType`; `PathItem.CoverImageURL`, `CoverUploaded`
- Produces: `UploadCover(ctx, v, pathID, r io.Reader) (*PathItem, error)`, `DeleteCover(ctx, v, pathID) (*PathItem, error)`, `Cover(ctx, pathID) (*Image, error)`
- Produces: `POST/DELETE /api/learning-paths/:id/cover`, `GET /api/learning-paths/:id/cover`

- [ ] **Step 1: 写失败测试**

`cover_service_test.go`：
- 上传 PNG → `CoverUploaded=true`，`CoverImageURL` 含 `/api/learning-paths/:id/cover?v=`；
- 替换上传清理旧 key；
- 删除上传后回退外链/空；
- 非图片/空文件/超 2 MiB → 40001。

`handler_test.go`：
- 作者上传/删除/读取；普通用户对他人路线 404/403；未上传 GET 404；缓存头存在。

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test -p 1 ./internal/learning ./internal/learningapi -run 'Test.*Cover' -v`

Expected: FAIL。

- [ ] **Step 3: 迁移与模型**

```sql
ALTER TABLE public.learning_paths
    ADD COLUMN cover_key varchar(255) NOT NULL DEFAULT '',
    ADD COLUMN cover_content_type varchar(100) NOT NULL DEFAULT '';
```
模型增加字段；`pathItemColumns`、`pathRow`、`pathRow.item()` 增加 `cover_key/cover_content_type`、`CoverImageURL`、`CoverUploaded`。

- [ ] **Step 4: 实现封面服务**

- 图片类型/大小校验同站点图片；目录 `learning-paths/covers`；
- 上传/替换/删除使用现有 `storage.Storage`；
- 学习服务增加 `store storage.Storage`：`NewService(repo, opts ...Option)`，`WithStorage(store)`；main/router 传 storage。
- `LearningPath` 更新列包含 `cover_key/cover_content_type`。

- [ ] **Step 5: 路由**

`learningapi.RegisterRoutes(public, api, uploads, svc, opts...)`：
- `GET` 挂 public；
- `POST/DELETE` 挂 uploads（multipart 40 MiB 组，实际 2 MiB 由 service 限制）；
- handler 返回 `PathItem`，公开图片返回二进制和 `Cache-Control`。

- [ ] **Step 6: 运行测试确认通过**

Run: `cd apps/server && go test -p 1 ./internal/learning ./internal/learningapi`

Expected: PASS。

- [ ] **Step 7: 提交**

```bash
git add apps/server/migrations/0009_learning_path_cover_upload.* apps/server/internal/learning apps/server/internal/learningapi apps/server/internal/router/router.go
git commit -m "feat(learning): add cover upload support"
```

---

### Task 4: OpenAPI、生成类型与前端 API

**Files:**
- Modify: `packages/api/openapi.yaml`
- Modify: `apps/web/src/api/schema.d.ts`（生成）
- Modify: `apps/web/src/api/types.ts`
- Modify: `apps/web/src/api/learning.ts`
- Modify: `apps/web/src/api/problems.ts`（如 list item 类型未变则不改）

**Interfaces:**
- Produces types: `LearningPathItem.coverImageUrl/coverUploaded`; `LearningProblemSummary.createdBy/isPublic`; `LearningPathHideProblemsResult`.
- Produces API: `hideLearningPathProblems(id)`, `uploadLearningPathCover(id,file)`, `deleteLearningPathCover(id)`.

- [ ] **Step 1: 更新 OpenAPI**

- `LearningPathItem` 增加 `coverImageUrl`、`coverUploaded`，加入 required；
- `LearningProblemSummary` 增加 `createdBy`、`isPublic`，加入 required；
- 新增 `LearningPathHideProblemsResult` 与对应 response；
- 新增 `/learning-paths/{id}/hide-problems`、`/learning-paths/{id}/cover`（GET/POST/DELETE）；
- 更新 `priceCoins` 描述，删除「必须未公开」；
- 更新 `LearningPathInput.sortOrder` 描述，作者 UI 不再提供。

- [ ] **Step 2: 生成类型**

Run: `corepack pnpm gen:api`
Expected: schema 更新，typecheck 报缺少新 required 字段。

- [ ] **Step 3: 更新前端类型与 API**

`types.ts` 增加 `LearningPathHideProblemsResult`。
`api/learning.ts` 增加：
```ts
export const hideLearningPathProblems = (id: number | string) =>
  http.post<LearningPathHideProblemsResult>(`/learning-paths/${id}/hide-problems`)
export const uploadLearningPathCover = (id, file) => { ... postForm ... }
export const deleteLearningPathCover = (id) => http.delete<LearningPathItem>(...)
```

- [ ] **Step 4: 修复测试工厂**

所有 `LearningPathItem` fixture 增加 `coverImageUrl: ''`、`coverUploaded: false`；`LearningProblemSummary` fixture 增加 `createdBy`、`isPublic`。

- [ ] **Step 5: 类型检查**

Run: `corepack pnpm --filter web exec vue-tsc -b --pretty false`
Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add packages/api/openapi.yaml apps/web/src/api
git commit -m "feat(api): add learning path hide and cover contracts"
```

---

### Task 5: 节点弹窗题目选择与移除排序

**Files:**
- Modify: `apps/web/src/components/learning/LearningNodeDialog.vue`
- Modify: `apps/web/src/components/learning/LearningNodeDialog.spec.ts`
- Modify: `apps/web/src/views/LearningPathEditView.vue`
- Modify: `apps/web/src/views/LearningPathEditView.spec.ts`
- Modify: `apps/web/src/utils/learning.ts`（如需按 parent 分组辅助）

**Interfaces:**
- 移除 `LearningNodeDialog` 的 `paid` prop；保留 `canManageAll`。
- 移除节点弹窗排序 InputNumber；保留内部 `sortOrder`。
- 移除编辑页节点上移/下移与相关状态。

- [ ] **Step 1: 写失败测试**

`LearningNodeDialog.spec.ts`：
- 普通作者 `listProblems` 调用为 `{pageSize:100}`，不传 `scope/includeHidden`；
- 管理员调用 `{scope:'all', includeHidden:true, pageSize:100}`；
- 带 `paid` 不再影响查询（删除旧测试或改为 canManageAll）；
- 已有隐藏题在编辑时显示、可删除；普通作者下拉不显示隐藏题。

`LearningPathEditView.spec.ts`：
- 作者和管理员编辑页都不存在 `path-sort`；
- 节点行没有「上移」「下移」按钮；
- 现有创建/更新节点 input 仍保留 `sortOrder` 默认值。

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/learning/LearningNodeDialog.spec.ts src/views/LearningPathEditView.spec.ts`

Expected: FAIL。

- [ ] **Step 3: 修改题目查询**

`problemQuery`：
```ts
const base = keyword ? { keyword, pageSize } : { pageSize }
if (!props.canManageAll) return base
return { ...base, scope: 'all' as const, includeHidden: true }
```
删除 `paid` prop 与父组件传参。

- [ ] **Step 4: 移除排序 UI**

- 删除节点弹窗「排序」AppFormField/InputNumber。
- 删除编辑页路线排序 AppFormField。
- 删除节点表格上移/下移按钮与 `moveNode`、`canMoveUp/Down`、`siblingsOf`、`reordering`、`toNodeInput`。
- 保留 `form.sortOrder`：新建节点用 `defaultSortOrder()`，编辑节点保留原值。

- [ ] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/learning/LearningNodeDialog.spec.ts src/views/LearningPathEditView.spec.ts`

Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add apps/web/src/components/learning apps/web/src/views/LearningPathEditView.vue apps/web/src/views/LearningPathEditView.spec.ts
git commit -m "feat(learning): simplify node problem selection and remove author sorting"
```

---

### Task 6: 一键隐藏按钮与封面编辑 UI

**Files:**
- Modify: `apps/web/src/views/LearningPathEditView.vue`
- Modify: `apps/web/src/views/LearningPathEditView.spec.ts`
- Create: `apps/web/src/components/learning/LearningPathCoverField.vue`
- Create: `apps/web/src/components/learning/LearningPathCoverField.spec.ts`

**Interfaces:**
- Edit page consumes `hideLearningPathProblems`, `uploadLearningPathCover`, `deleteLearningPathCover`.
- Cover field props `{ modelValue: string; imageUrl: string; uploaded: boolean; pathId: number | null }`; emits `update:modelValue`, `uploaded`, `removed`.
- 编辑页按钮 `data-test="hide-path-problems"`；封面模式 `data-test="cover-mode"`、上传输入 `data-test="cover-file"`、移除 `data-test="cover-remove"`。

- [ ] **Step 1: 写失败测试**

`LearningPathEditView.spec.ts`：
- 全部自有题时 `hide-path-problems` 可用；含他人题/无题目/题目缺失时禁用并显示原因；
- 点击确认调用 `hideLearningPathProblems(pathId)`，toast 成功并刷新树；
- 保存金币不受隐藏禁用影响；
- 作者/管理员都看不到排序（Task 5 已覆盖）。

`LearningPathCoverField.spec.ts`：
- 外链模式输入/预览；
- 上传模式选择图片调用上传；上传成功 emit；
- 移除上传调用删除并回退外链/占位；
- 新路线未保存时上传禁用/提示。

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/LearningPathEditView.spec.ts src/components/learning/LearningPathCoverField.spec.ts`

Expected: FAIL。

- [ ] **Step 3: 实现隐藏按钮**

编辑页计算：
```ts
const problemRefs = computed(() => flattenLearningNodes(nodes.value).flatMap(n => n.problemIds))
const problemSummaries = computed(() => flattenLearningNodes(nodes.value).flatMap(n => n.problems))
const canHideProblems = computed(() => {
  const uid = auth.user?.id
  return Boolean(uid) && problemRefs.value.length > 0 &&
    problemSummaries.value.length === problemRefs.value.length &&
    problemSummaries.value.every(p => p.createdBy === uid)
})
```
按钮状态与确认框；调用 API；成功后 `load()`。金币字段保持不变。

- [ ] **Step 4: 实现封面组件**

- 模式切换「外链 / 上传」；
- 外链模式复用 `validateCoverUrl`；
- 上传模式预览 `imageUrl`，上传/移除；
- 新路线 `pathId=null` 时提示先保存。

- [ ] **Step 5: 替换编辑页封面输入**

用 `LearningPathCoverField` 替换原封面 InputText；保存时仍提交 `coverUrl` 外链。

- [ ] **Step 6: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/LearningPathEditView.spec.ts src/components/learning/LearningPathCoverField.spec.ts`

Expected: PASS。

- [ ] **Step 7: 提交**

```bash
git add apps/web/src/views/LearningPathEditView.vue apps/web/src/views/LearningPathEditView.spec.ts apps/web/src/components/learning
git commit -m "feat(learning): add hide-problems action and cover field"
```

---

### Task 7: 后台路线排序与节点排序

**Files:**
- Modify: `apps/web/src/views/AdminLearningPathsView.vue`
- Modify: `apps/web/src/views/AdminLearningPathsView.spec.ts`
- Create: `apps/web/src/components/admin/LearningPathNodeSortDialog.vue`
- Create: `apps/web/src/components/admin/LearningPathNodeSortDialog.spec.ts`

**Interfaces:**
- Admin path list: `data-test="path-sort-up"` / `path-sort-down`；节点排序按钮 `data-test="path-node-sort"`。
- Node sort dialog props `{ visible; pathId; title }`; emits `update:visible`, `saved`.

- [ ] **Step 1: 写失败测试**

`AdminLearningPathsView.spec.ts`：
- 管理员看到路线排序与节点排序入口；普通用户/无权限不显示；
- 上移/下移交换相邻同类型路线 `sortOrder`，调用 `updateLearningPath`；
- 打开节点排序弹窗传入 path。

`LearningPathNodeSortDialog.spec.ts`：
- 打开时加载树，按深度展示；
- 同级上移/下移调用 `updateLearningNode` 两次，交换 sortOrder；
- 跨父节点不移动；取消/关闭不写。

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/AdminLearningPathsView.spec.ts src/components/admin/LearningPathNodeSortDialog.spec.ts`

Expected: FAIL。

- [ ] **Step 3: 路线排序**

在 `AdminLearningPathsView` 增加 `movePath(item, delta)`：
- 按 `isOfficial` 分组找相邻项；
- 交换 `sortOrder`；
- 调用 `updateLearningPath` 更新两条（保留 title/description/coverUrl/isPublic/priceCoins/isActive/isOfficial）。
- 更新 UI 操作列。

- [ ] **Step 4: 节点排序弹窗**

新组件：
- `getLearningTree(pathId)`；
- `flattenLearningNodes` + depth；
- 按 `parentId` 分组，同级上移/下移；
- 交换 `sortOrder` 并调用 `updateLearningNode` 完整 input；
- 关闭/成功后 emit。

- [ ] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/AdminLearningPathsView.spec.ts src/components/admin/LearningPathNodeSortDialog.spec.ts`

Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add apps/web/src/views/AdminLearningPathsView.vue apps/web/src/views/AdminLearningPathsView.spec.ts apps/web/src/components/admin/LearningPathNodeSortDialog.vue apps/web/src/components/admin/LearningPathNodeSortDialog.spec.ts
git commit -m "feat(admin): move learning path sorting to admin"
```

---

### Task 8: 封面展示、E2E 与文档同步

**Files:**
- Modify: `apps/web/src/views/LearningPathListView.vue`
- Create/Modify: `apps/web/e2e/learning-path-editing.spec.ts`
- Modify: `docs/开发日志.md`
- Modify: `DEVELOPMENT.md` / `plan.md`（按 dev-docs-sync 要求）

**Interfaces:**
- 列表封面使用 `item.coverImageUrl || item.coverUrl`。

- [ ] **Step 1: 更新封面展示**

`LearningPathListView.vue` 的封面 `v-if` 和 `src` 改为 `coverImageUrl || coverUrl`；详情页如果展示封面也同步。

- [ ] **Step 2: E2E**

覆盖：
- 作者编辑路线，选择公开题保存；
- 全部自有题时一键隐藏成功；含他人题按钮禁用；
- 后台路线排序；
- 后台节点排序弹窗；
- 外链封面保存；上传封面后列表显示上传 URL。

- [ ] **Step 3: 全量验证**

Run:
```bash
cd apps/server && go test -p 1 ./internal/learning ./internal/learningapi ./internal/problem
corepack pnpm --filter web test
corepack pnpm --filter web exec vue-tsc -b --pretty false
corepack pnpm --filter web build
corepack pnpm --filter web lint
```
Expected: PASS。

- [ ] **Step 4: 文档同步**

使用 `dev-docs-sync` 的要求更新 `DEVELOPMENT.md`、`plan.md`、`docs/开发日志.md`，记录：
- 学习路线免费/付费题目规则；
- 一键隐藏语义与限制；
- 后台排序入口；
- 封面外链/上传；
- 迁移 `0009`。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/views/LearningPathListView.vue apps/web/e2e/learning-path-editing.spec.ts docs DEVELOPMENT.md plan.md
git commit -m "docs: sync learning path editing changes"
```
