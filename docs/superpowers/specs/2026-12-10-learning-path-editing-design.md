# 学习路线编辑、一键隐藏、后台排序与封面上传设计

> 目标：修正学习路线题目选择与付费限制，提供路线级「一键隐藏题目」，把排序收回到后台管理，并让封面同时支持外链与上传。

## 1. 背景与现状

- 学习路线编辑页 `apps/web/src/views/LearningPathEditView.vue` 负责路线信息、节点树、节点排序和节点编辑。
- 节点题目选择在 `apps/web/src/components/learning/LearningNodeDialog.vue`，通过 `listProblems` 远程搜索；当前 `paid` 会改变查询范围：
  - 免费路线只显示公开题；
  - 付费路线使用 `includeHidden=true`，但仍会在后端被 `validateNodeProblems` 以「付费路线只能引用未公开题目」拒绝公开题。
- 后端 `apps/server/internal/learning/node_service.go` 当前规则：
  - 免费路线只能引用公开题；
  - 付费路线只能引用未公开题。
- 题目隐藏由 `problems.is_public=false` 表示；隐藏题默认不出现在题库列表。学习路线的树接口目前对付费路线才返回隐藏题摘要，免费路线只返回公开题摘要。
- 题目被活跃学习路线引用时，普通题目下线会被 `IsProblemInActivePath` 阻止。
- 排序字段 `sort_order` 同时存在于路线与节点；编辑页对路线排序只对官方路线管理员显示，节点有上移/下移和排序数字。
- 封面目前只有 `learning_paths.cover_url` 外链字段，没有上传能力。
- 现有管理入口 `AdminLearningPathsView.vue` 已可列出全部路线、编辑、下架与恢复；管理员打开的是同一个编辑页。

## 2. 已确认的产品决定

1. **一键隐藏作用于整条路线**。编辑页提供「一键隐藏本路线题目」按钮，不隐藏是默认状态；点击后隐藏该路线所有节点引用的题目。
2. **付费路线允许包含公开题**。付费/免费只影响路线收费，不再限制题目可见性；即使路线中存在他人的题目、无法隐藏，也仍然可以设置金币。
3. **隐藏后题目仍按路线权限显示**。隐藏只影响题库公开列表，不把题目从学习路线中移除；免费路线访问者仍可在线路内看到该题，付费路线仍只对购买者开放。
4. **排序全部收回到后台**。作者编辑页不再出现路线排序字段、节点排序字段、节点上移/下移；路线排序在后台学习路线列表完成，节点排序在后台的节点排序弹窗完成。
5. **封面同时支持外链和上传**。编辑页用「外链 / 上传」两种模式；上传失败或外链为空时回退到占位图。

## 3. 目标与非目标

### 目标

- 普通作者与管理员都能在路线节点中选择所有**公开题**；管理员还可选择隐藏题。
- 已存在于节点中的隐藏题继续显示、可移除，但不能从普通作者的搜索下拉中重新添加。
- 路线级「一键隐藏」：
  - 仅当路线所有引用题目都存在且 `created_by = 当前用户` 时允许；
  - 任意题目属于他人时按钮禁用并说明原因，但金币仍可设置；
  - 隐藏只设置 `problems.is_public=false`，不影响学习路线访问。
- 路线树对有权访问该路线的查看者返回所有引用题目的摘要，包括隐藏题。
- 付费路线可以包含公开题，移除现有「付费只能隐藏题」和「隐藏题不能公开」的限制。
- 作者编辑页完全移除排序 UI；后台学习路线列表提供路线排序，后台提供节点排序弹窗。
- 封面支持外链 URL 和上传图片；上传图片有预览、替换、移除。
- 迁移新列、更新 OpenAPI、后端测试、前端单测和 E2E。

### 非目标

- 不做题目级别的「仅在本路线隐藏」新字段；隐藏仍然是题目全局 `is_public`。
- 不做自由拖拽排序；后台排序使用上移/下移。
- 不做批量导入封面、裁剪、多分辨率或 GIF 首帧处理。
- 不改变题目正文、测试数据、题解或购买流程。
- 不新增独立权限；一键隐藏和后台排序继续使用 `learning_path.official.manage` / 路线作者权限。
- 不改变官方路线创建后不可修改官方标记的规则。

### 反目标

- 不允许普通作者隐藏他人的题目。
- 不允许通过一键隐藏影响无法确认存在或归属的题目。
- 不允许付费路线在所有题目公开时仍假装题目内容受限；UI 需说明付费主要解锁路线结构。
- 不允许作者编辑页继续出现排序控件。
- 不允许封面外链绕过 http(s) 校验，或上传非图片/超大文件。

## 4. 方案选择

### 4.1 隐藏动作的位置

- **方案 A：路线编辑页路线级按钮（选用）**。在价格附近提供「一键隐藏本路线题目」按钮，点击确认后调用路线级接口。范围明确、无需新增节点级状态；符合「整条路线」的确认结果。
- 方案 B：节点弹窗里的「保存时隐藏所选题目」开关。粒度细，但与「整条路线」确认结果不一致，且编辑已有节点时容易被已有引用阻挡。
- 方案 C：后台管理页的批量操作。普通作者无法使用，不符合需求。

选择 A。

### 4.2 隐藏后的路线可见性

- **方案 A：隐藏只影响题库，路线内仍展示（选用）**。`Tree` 对有权访问路线的查看者返回隐藏题摘要；免费路线访问者能看到路线内隐藏题，付费路线仅购买者可见。
- 方案 B：只能付费路线隐藏。会限制免费路线，且与「免费/付费都可勾选未隐藏题」不一致。
- 方案 C：隐藏后彻底不可见。会破坏路线引用和作者自己的学习路线。

选择 A。

### 4.3 付费路线的题目可见性

- **方案 A：解除付费/免费题目限制（选用）**。付费路线可包含公开题，移除后端「付费只能隐藏题」校验和「题目在付费路线中不能公开」保护。
- 方案 B：保持付费路线必须隐藏题。与「存在别人的题也可以设置金币」冲突。

选择 A；在 UI 中提示：公开题可以直接在题库访问，付费主要解锁路线组织与顺序。

### 4.4 排序后台化

- **方案 A：后台路线列表排序 + 后台节点排序弹窗（选用）**。作者编辑页完全移除排序；管理员在 `AdminLearningPathsView` 上移/下移路线，并通过弹窗对单条路线的节点做同级上移/下移。
- 方案 B：只保留管理员在编辑页排序。作者仍会看到编辑页里的排序入口，不满足「去除编辑里面的排序模块」。
- 方案 C：只做路线排序，节点排序继续给作者。不满足「路线和节点都移后台」。

选择 A。

### 4.5 封面存储

- **方案 A：外链 + 上传并存（选用）**。保留 `cover_url` 外链；新增 `cover_key` / `cover_content_type` 存上传文件。`coverImageUrl` 为对外展示地址：有上传用上传，否则用外链。
- 方案 B：只允许上传。破坏现有外链封面。
- 方案 C：只允许外链。不满足上传需求。

选择 A。

## 5. 设计

### 5.1 数据模型

`learning_paths` 新增：

```sql
ALTER TABLE public.learning_paths
    ADD COLUMN cover_key varchar(255) NOT NULL DEFAULT '',
    ADD COLUMN cover_content_type varchar(100) NOT NULL DEFAULT '';
```

迁移：`apps/server/migrations/0009_learning_path_cover_upload.up.sql` / `.down.sql`。

Go 模型 `LearningPath` 增加：

```go
CoverKey         string `gorm:"column:cover_key;size:255;not null;default:''"`
CoverContentType string `gorm:"column:cover_content_type;size:100;not null;default:''"`
```

`ProblemState` 增加 `CreatedBy int64`，用于判断一键隐藏的归属。

`ProblemSummary` 增加：

```go
CreatedBy int64 `json:"createdBy"`
IsPublic  bool  `json:"isPublic"`
```

`IsPublic` 便于编辑页显示隐藏状态；`CreatedBy` 用于判断整条路线题目是否都属于当前账号。

`PathItem` 增加：

```go
CoverImageURL string `json:"coverImageUrl"` // 上传优先，否则外链；供列表/详情展示
CoverUploaded bool   `json:"coverUploaded"` // 当前是否使用上传封面
```

`CoverURL` 继续表示后台填写的外链地址。

### 5.2 题目选择规则

节点保存时，后端 `validateNodeProblems(ctx, viewer, ids)` 改为：

1. 所有 ID 必须存在；
2. `is_public=true` 的题目允许；
3. `is_public=false` 且 `created_by=viewer.UserID` 的题目允许；
4. 拥有 `learning_path.official.manage` 的管理员允许任意隐藏题；
5. 其他隐藏题返回「题目不存在或不可用」。

前端 `LearningNodeDialog` 的题目查询：

- 普通作者：只查公开题（`listProblems` 默认范围），即「未隐藏题目都可勾选」。
- 管理员：`scope=all&includeHidden=true`，可管理官方路线中的隐藏题。
- 编辑已有节点时，`editing.problems` 中已有的隐藏题继续显示在已选题表格里；可移除，但普通作者的搜索下拉不重新提供隐藏题。

移除 `LearningNodeDialog` 的 `paid` prop 和所有按付费切换查询范围的逻辑。

### 5.3 路线树可见性

`Service.Tree` 在通过 `CanAccessPath` 之后，题目摘要查询从「仅付费路线包含隐藏题」改为：

```go
summaries, err := s.repo.ProblemSummaries(ctx, ids, true)
```

即：任何有权访问该路线的查看者都能看到路线内引用的题目摘要，包括隐藏题。非购买者的付费路线仍会在摘要查询前返回 `Locked`，不泄露节点。

### 5.4 付费路线限制移除

- 删除 `validateNodeProblems` 的 `paid` 参数和「付费路线只能引用未公开题目」校验。
- `UpdatePath` 删除 `p.PriceCoins > 0` 时调用 `validatePathPaidProblems` 的分支。
- 删除 `validatePathPaidProblems`。
- 问题服务删除 `LearningGuard.IsProblemInPaidPath` 接口和 `update()` 中「题目被付费学习路线引用，不能公开」的保护。
- 付费路线仍保留 `priceCoins`、购买记录和 `CanAccessPath` 的路线访问控制；只是不再把题目本身当作付费墙。
- UI 在价格字段旁提示：「公开题可直接在题库访问；付费主要解锁路线结构与组织。」

### 5.5 一键隐藏

新增后端方法：

```go
func (s *Service) HidePathProblems(ctx context.Context, v Viewer, pathID int64) (int64, error)
```

流程：

1. `writablePath` 校验路线作者/管理员与官方/上下架规则。
2. 读取路线全部节点，收集去重后的题目 ID。
3. 没有题目时返回 `0`（前端提示没有可隐藏题目）。
4. 读取 `ProblemStates`；任一题目不存在则返回校验错误。
5. 任一题目 `CreatedBy != v.UserID` 时返回校验错误：
   `路线包含他人创建的题目，无法一键隐藏`。
6. 只更新当前为公开的题目：`UPDATE problems SET is_public=false, updated_at=now() WHERE id IN (...) AND created_by = ? AND is_public = true`。
7. 返回本次新隐藏的题目数量。

仓储方法：

```go
func (r *Repository) HideProblems(ctx context.Context, ownerID int64, ids []int64) (int64, error)
```

使用 SQL 保证归属条件在数据库层也成立；不需要经过题目服务，避免 `IsProblemInActivePath` 对当前路线引用的阻挡。

接口：

```text
POST /api/learning-paths/:id/hide-problems
  auth required + writable path
  response: { hiddenCount: number }
```

写审计目标 `learning_path`，摘要「一键隐藏学习路线题目」。

前端编辑页：

- 计算 `problemRefs = 所有节点 problemIds`，`problemSummaries = 所有节点 problems`。
- `canHideProblems = problemRefs.length > 0 && problemSummaries.length === problemRefs.length && problemSummaries.every(p => p.createdBy === auth.user.id)`。
- 在价格字段附近增加「题目可见性」区域：
  - 按钮「一键隐藏本路线题目」，默认不执行；
  - 可点击时先确认：将隐藏 N 道题，隐藏后题库不再公开，但路线内仍按权限展示；
  - 不可点击时显示原因：
    - 路线没有题目；
    - 路线包含他人创建的题目，无法一键隐藏，但仍可设置金币；
    - 部分题目已不存在，请先修复节点。
- 成功 toast「已隐藏 N 道题目」，并 `load()` 刷新树。

### 5.6 排序后台化

#### 作者编辑页

移除：

- 路线「排序」InputNumber；
- 节点表格「上移」「下移」按钮；
- 节点弹窗「排序」InputNumber；
- `moveNode`、`canMoveUp`、`canMoveDown`、`siblingsOf`、`reordering` 等排序状态与逻辑。

保留内部 `sortOrder` 字段：

- 新建路线仍由后端分配排序；
- 新建节点仍使用 `defaultSortOrder()` 追加到同级末尾；
- 编辑节点保留原 `sortOrder`；
- 提交输入仍带 `sortOrder`，避免整体替换时清零。

#### 后台路线排序

`AdminLearningPathsView` 增加「排序」列/操作：

- 对同一 `isOfficial` 分组内的相邻路线提供「上移」「下移」。
- 交换两条路线的 `sortOrder`，使用现有 `updateLearningPath`（仅管理员可以改排序）逐条提交；成功后 `load()`。
- 官方路线始终排在自定义路线之前，不跨组移动。

#### 后台节点排序

新增 `apps/web/src/components/admin/LearningPathNodeSortDialog.vue`：

- 由 `AdminLearningPathsView` 的「节点排序」按钮打开，传入 path id/title。
- 打开时 `getLearningTree(pathId)`，按层级展平节点，按 `parentId` 分组。
- 每一行显示缩进、标题、当前排序；同级上移/下移。
- 交换同级 `sortOrder` 后调用 `updateLearningNode`（完整节点 input），成功后重新加载。
- 只有拥有 `learning_path.official.manage` 的管理员能看到该按钮；普通作者编辑页没有排序入口。

### 5.7 封面外链与上传

#### 数据读取

- `PathItem.CoverURL` 继续为外链。
- `PathItem.CoverImageURL` 为对外展示地址：
  - `cover_key` 非空 → `/api/learning-paths/{id}/cover?v=<updatedAtUnixNano>`；
  - 否则 → `CoverURL`。
- `PathItem.CoverUploaded` 表示当前是否有上传封面。
- 列表、详情、后台封面预览统一使用 `coverImageUrl || coverUrl`。

#### 上传接口

```text
POST   /api/learning-paths/:id/cover   multipart file
DELETE /api/learning-paths/:id/cover
GET    /api/learning-paths/:id/cover   公开读取；未上传 404
```

- 上传要求路线可写；管理员/作者可用。
- 最大 2 MiB，PNG/JPEG/WebP/GIF，magic bytes 校验，复用现有 `storage.Storage`。
- 存储目录 `learning-paths/covers`；上传成功删除旧文件；删除封面只清空 key/type，不清除外链。
- 公开读取带 `Cache-Control: public, max-age=31536000, immutable`；URL 带 `?v=` 版本参数。
- 为支持上传，`learningapi.RegisterRoutes` 增加 `public` 与 `uploads` 分组参数；路由注册在 `uploads` 组，避免 1 MiB JSON 限制。

#### 编辑页封面 UI

- `coverMode = 'url' | 'upload'`。
- 编辑已有路线时：`coverUploaded=true` 默认进入上传模式，否则外链模式。
- 外链模式：保留现有 URL InputText + 外链校验 + 预览。
- 上传模式：
  - 显示 `coverImageUrl` 预览；隐藏 file input；
  - 「上传封面」按钮；未保存的新路线提示「先保存路线再上传封面」；
  - 「移除上传封面」按钮，调用 DELETE 后回退到外链/占位。
- 保存路线仍提交 `coverUrl` 外链字段；上传资源独立管理。

## 6. API / OpenAPI 变更

新增：

- `POST /learning-paths/{id}/hide-problems` → `LearningPathHideProblemsResponse { hiddenCount }`
- `POST /learning-paths/{id}/cover`（multipart）
- `DELETE /learning-paths/{id}/cover`
- `GET /learning-paths/{id}/cover`（公开图片）

模型变更：

- `LearningPathItem`：`coverImageUrl`、`coverUploaded`。
- `LearningPathProblemSummary`：`createdBy`、`isPublic`。
- 新增 `LearningPathHideProblemsResult`。
- `LearningPathInput` 不新增字段；排序仍可提交但作者 UI 不再提供。

## 7. 权限与安全

- 一键隐藏要求 `writablePath` 且所有题目 `created_by = 当前用户`；管理员也不能隐藏他人题目（按确认的产品规则）。
- 隐藏只更新 `is_public`，不删除题目、测试数据或提交。
- 隐藏题仍可通过路线按权限访问，这是本次确认的行为；付费路线的购买访问控制仍由 `CanAccessPath` 负责。
- 封面外链仍只允许 http(s)；上传只允许位图 magic bytes，2 MiB 上限。
- 后台路线/节点排序要求 `learning_path.official.manage`；普通作者无法调用排序管理 UI，但现有更新 API 对普通作者忽略 `sortOrder`，不扩大权限。
- 删除路线不删除封面文件（软删除可恢复）；重复上传/删除封面时旧对象 best-effort 清理。

## 8. 测试

后端：

- 学习路线节点：免费/付费均可引用公开题；自己的隐藏题可引用；他人的隐藏题被拒绝（普通作者）；管理员可引用隐藏题。
- 路线树：免费路线访问者能看到隐藏题摘要；付费未购买仍 `locked` 且不泄露；`ProblemSummary.createdBy/isPublic` 正确。
- 付费路线：包含公开题可保存；`priceCoins>0` 不再触发公共题拒绝；题目可公开/隐藏不再被付费路线保护阻挡。
- 一键隐藏：全部自有题成功并返回数量；包含他人题失败；重复隐藏返回 0；不存在的题目失败；隐藏后树仍返回题目。
- 封面：上传/替换/删除/读取；非图片、超大、空文件；旧文件清理；未上传 404；外链仍可保存。
- 后台节点排序：同级交换、跨父节点拒绝、权限 403。
- OpenAPI 生成与 handler 测试。

前端：

- `LearningNodeDialog.spec`：普通作者只查公开题；管理员 includeHidden；付费不影响查询；已有隐藏题保留、可移除。
- `LearningPathEditView.spec`：作者看不到路线排序、节点上移/下移；一键隐藏按钮可用/禁用条件、确认、API 调用、刷新。
- `AdminLearningPathsView.spec`：路线同级上移/下移；打开节点排序弹窗；非管理员无排序入口。
- `LearningPathNodeSortDialog.spec`：层级展示、同级移动、API 调用。
- 封面：外链/上传模式切换、预览、上传/移除调用、空状态。
- E2E：作者编辑路线，选择公开题、保存、一键隐藏；后台路线排序；后台节点排序；封面外链与上传。

## 9. 验收标准

- 免费和付费路线都能勾选所有公开题；付费路线可包含公开题并设置金币。
- 路线含他人题目时一键隐藏按钮禁用并给出原因，金币仍可保存。
- 全部题目自有时可一键隐藏；隐藏后题库不再公开，但路线访问者仍能看到题目。
- 作者编辑页没有任何排序字段或节点上移/下移；后台可对路线排序，并可打开节点排序弹窗调整同级节点顺序。
- 封面可填外链，也可上传/替换/移除；列表与详情优先展示上传封面。
- 既有学习路线购买、进度、树展示、官方路线权限无回归。
- 后端测试、前端单测、`vue-tsc`、`build`、`lint`、相关 E2E 通过。

## 10. 留给实现者的决定

- 后台节点排序弹窗的视觉样式、缩进方式和移动端布局。
- 一键隐藏按钮的确切图标、颜色与提示文案，但必须区分「可隐藏」「含他人题目」「无题目」「题目缺失」四种状态。
- 封面预览高度与占位图样式。
- 是否在路线列表卡片上显示「已上传封面」标识，默认不显示。
