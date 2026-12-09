# 页脚重做、系统版本、感谢页与关于平台设计

> 目标：把系统版本、感谢页、关于平台集中到后台可维护，并重做公开页脚，使页脚成为站点信息、支持入口与运行数据的统一出口。

## 1. 背景与现状

- 页脚在 `apps/web/src/components/layout/SiteFooter.vue`，目前只有版权、ICP/公安备案、自定义说明、运行天数和访问量，排版为单列小字。
- 页脚数据来自 `GET /api/site` 的 `footer` 字段；后台编辑在 `apps/web/src/views/AdminSiteView.vue` 的「页脚」Tab。
- 站点配置是 `apps/server/internal/site` 下的单行 `site_settings`，Logo/favicon 上传、存储、公开读取、缓存破坏已经形成完整链路，感谢页二维码可以直接复用。
- 版本号目前来自 `apps/web/src/config/app.ts` 的 `APP_VERSION`（构建变量，当前默认 `M4-C`），只出现在侧栏、登录页和首页状态卡；没有后台版本设置，也没有在页脚展示。
- 前端已有 `MarkdownEditor` / `MarkdownView`（基于 md-editor-v3，渲染前经过 `sanitize-html`），关于平台适合用 Markdown 后台编辑，不需要新做富文本编辑器。
- 路由在 `apps/web/src/router/index.ts`，公开页面挂在 `DefaultLayout` 下；新增 `/about`、`/thanks` 可以直接复用现有布局、导航和页脚。
- 权限 `site.settings.manage` 已覆盖整个站点设置页，本次不新增权限。

## 2. 目标与非目标

### 目标

- 系统版本由后台维护，默认 `V1.0`，格式为 `V<主版本>.<次版本>`；页脚展示版本号，侧栏、登录页、首页状态卡统一读取同一个值。
- 后台可设置感谢页文案与感谢人员名单，可上传/移除一张捐赠二维码图片。
- 新增公开感谢页 `/thanks`，采用方案 B：左侧「致谢终端」代码雨面板，右侧捐赠二维码与说明；移动端上下堆叠。
- 后台可编辑关于平台内容，包含：关于平台、联系我们、隐私政策、服务条款、帮助文档。
- 新增公开关于平台页 `/about`，左侧锚点导航，右侧 Markdown 内容区块。
- 重做公开页脚：品牌区、平台/学习/支持三组链接、运行数据区、底部版权与备案；移动端自适应。
- 页脚提供「关于平台」「致谢名单」「帮助文档」「联系我们」「隐私政策」「服务条款」入口。
- 所有后台写操作写中文审计，继续使用 `site.settings.manage`。
- 配置缺失、接口失败、图片未上传时页面有合理回退，不出现空白或崩溃。

### 非目标

- 不做支付、捐赠金额、订单、捐赠者等级或自动对账。
- 不做自由页面搭建器、自定义 HTML、脚本或外部 iframe。
- 不做关于平台的多级文档树、全文搜索、版本历史或草稿/发布流。
- 不做感谢名单的自动排序、分组、头像、金额展示或分页。
- 不做版本号自动从 Git/CI 读取；版本升级仍由管理员在后台手动确认。
- 不改变现有权限模型，不新增独立权限。
- 不重做整站导航、首页或管理后台其他页面。

### 反目标

- 不允许通过关于平台 Markdown 注入脚本、事件处理器或 `javascript:` 链接。
- 不允许感谢名单或二维码绕过图片格式/大小校验。
- 不允许页脚因关于平台/感谢页接口失败而消失或报错。
- 不允许版本号出现两套来源（构建变量与后台设置同时生效）。
- 不允许代码雨在 `prefers-reduced-motion` 下仍然强制播放，或让名单无法被读屏软件读取。

## 3. 约束

- 后端：Go + Gin + GORM + PostgreSQL；迁移走 `apps/server/migrations`，由 `golang-migrate` 应用。
- 前端：Vue 3 + PrimeVue 4 + Pinia + Vue Router；API 类型由 `packages/api/openapi.yaml` 通过 `pnpm gen:api` 生成。
- 图片存储继续使用 `storage.Storage`；上传必须经过 magic bytes 校验，仅允许 PNG/JPEG/WebP/GIF。
- 公开站点配置读取无需登录；后台读写需要 `site.settings.manage`。
- 站点配置是单例 `site_settings` 行；结构化内容使用 `dbtypes.JSON[T]` 存 JSONB。
- 现有页脚字段（ICP、公安备案、版权、自定义说明、运行起始日、访问量开关）必须保留。
- 现有 `MarkdownEditor` 体积较大，只能出现在按需加载的管理页或异步组件中；关于平台公开页使用 `MarkdownView` 的异步渲染链路。

## 4. 方案选择

### 4.1 感谢页布局

- **方案 A：全景代码雨（未选用）**。整页 Canvas，名单全屏下落，中央浮层放二维码。视觉冲击最强，但可读性、移动端和性能成本最高。
- **方案 B：终端窗口 + 侧栏（选用）**。左侧玻璃面板内做代码雨，右侧固定二维码卡与说明，移动端堆叠。兼顾科技感、名单可读性和二维码可达性。
- **方案 C：命令行日志（未选用）**。名单逐行打字出现，克制但缺少「雨」的视觉冲击。

选择 B。代码雨限制在面板内，页面其余区域保持可读；二维码始终在首屏可见。

### 4.2 版本号存储

- **方案 A：`site_settings.site_version` 普通列（选用）**。单值、可校验、可直接出现在公开视图，迁移简单。
- 方案 B：放进 JSONB 配置。没有必要，且版本是高频展示字段。
- 方案 C：继续用构建变量。无法在后台维护，也会与页脚展示冲突。

选择 A。

### 4.3 感谢页与关于平台存储

- **方案 A：JSONB 文档 + 二维码独立列（选用）**。`thanks_json` 存文案与名单，`about_json` 存五个 Markdown 区块；二维码用 `thanks_qr_key` / `thanks_qr_content_type`，复用现有图片链路。
- 方案 B：每个区块一列或单独建表。字段多、迁移频繁，当前规模收益低。
- 方案 C：把感谢/关于内容塞进 `home_json`。职责混乱，首页读取会变重。

选择 A。

### 4.4 公开接口

- **方案 A：新增 `/site/thanks`、`/site/about`，基础 `/site` 只增加版本（选用）**。关于平台 Markdown 和感谢名单可能较大，按页面懒加载，避免每次站点初始化都传输。
- 方案 B：全部塞进 `GET /site`。实现简单，但基础配置变重，且首页/所有页面都要为未访问的页面付出传输成本。

选择 A。

### 4.5 页脚结构

- **方案 A：四区页脚（品牌 + 三组链接 + 状态 + 底部备案）（选用）**。信息层级清楚，能容纳「关于/感谢/帮助」入口，也保留现有备案和运行数据。
- 方案 B：保持单列，只追加链接。改动小，但达不到「更美观」的要求。
- 方案 C：做成大尺寸营销页脚。与当前控制台风格不一致，且占用过多首屏高度。

选择 A。

## 5. 设计

### 5.1 数据模型

`site_settings` 新增列：

```sql
ALTER TABLE public.site_settings
    ADD COLUMN site_version varchar(20) NOT NULL DEFAULT 'V1.0',
    ADD COLUMN thanks_qr_key varchar(255) NOT NULL DEFAULT '',
    ADD COLUMN thanks_qr_content_type varchar(100) NOT NULL DEFAULT '',
    ADD COLUMN thanks_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN about_json jsonb NOT NULL DEFAULT '{}'::jsonb;
```

迁移文件：`apps/server/migrations/0008_site_version_about_thanks.up.sql` / `.down.sql`。down 迁移删除上述五列。

Go 结构：

```go
type ThanksContent struct {
    Message string   `json:"message"`
    Donors  []string `json:"donors"`
}

type AboutContent struct {
    About   string `json:"about"`
    Contact string `json:"contact"`
    Privacy string `json:"privacy"`
    Terms   string `json:"terms"`
    Help    string `json:"help"`
}

type ThanksView struct {
    Message string   `json:"message"`
    Donors  []string `json:"donors"`
    QRURL   string   `json:"qrUrl"`
}
```

`Settings` 新增：

```go
SiteVersion        string                          `gorm:"column:site_version;size:20;not null;default:'V1.0'"`
ThanksQRKey        string                          `gorm:"column:thanks_qr_key;size:255;not null;default:''"`
ThanksQRContentType string                         `gorm:"column:thanks_qr_content_type;size:100;not null;default:''"`
Thanks             dbtypes.JSON[ThanksContent]     `gorm:"column:thanks_json;type:jsonb;not null;default:'{}'"`
About              dbtypes.JSON[AboutContent]      `gorm:"column:about_json;type:jsonb;not null;default:'{}'"`
```

`PublicView` 新增顶层 `version string`，让页脚、侧栏、首页状态卡共用。感谢页与关于平台不进入 `PublicView`，由独立接口返回。

`AdminView` 在公开视图之外新增：

```go
type AdminView struct {
    PublicView
    Deployment Deployment   `json:"deployment"`
    Thanks     ThanksView   `json:"thanks"`
    About      AboutContent `json:"about"`
}
```

`ThanksView.QRURL` 仅管理员和感谢页公开接口使用；URL 形如 `/api/site/thanks-qr?v=<unixnano>`，未上传时为空串。

### 5.2 默认值

版本默认 `V1.0`。

感谢页默认文案：

> 感谢每一位愿意支持 kapOJ 的人。你们的帮助，让这个平台可以继续运转、继续变好。

默认名单为空。

**空内容语义（已确认）：空 = 恢复默认。** 不新增 `content_initialized` 之类的标记列；读取时对整份文档做字段级零值判断，零值则回填默认内容并持久化。

- 感谢页：`message` trim 后为空且 `donors` 长度为 0 时，视为整份文档为零值，回填默认文案与空名单。只清空名单但保留文案，或只清空文案但保留名单，都不算零值，按管理员输入原样保存。
- 关于平台：五个区块全部 trim 后为空时，视为整份文档为零值，回填五段默认内容。只要有一个区块非空，就按输入原样保存；空区块在公开页显示统一占位（见 5.11），不再单独回填。
- 后台在感谢页与关于平台表单上明确提示：「清空全部内容并保存，将恢复默认内容」。
- 零值判断必须字段级实现，不能直接用 `== ThanksContent{}` 或 `== AboutContent{}`：JSONB 反序列化后的 `donors: []` 与 `nil` 在 `DeepEqual` 下不相等，需分别判断字符串 trim 后为空、切片长度为 0。

关于平台默认使用原创的通用占位内容，不逐字复制 Hydro：

- `about`：kapOJ 的定位、面向对象、提供的能力。
- `contact`：提示通过页脚公布的联系方式联系，并保留管理员后续补充的位置。
- `privacy`：说明收集账号与使用信息、用途、安全存储、访问与更新方式。
- `terms`：说明合理使用、禁止滥用、内容版权、服务变更与免责声明。
- `help`：评测状态含义、常见编译错误、比赛赛制、Markdown 使用提示。

### 5.3 版本规则

- 存储格式：`V<major>.<minor>`，例如 `V1.0`、`V1.12`、`V2.0`。
- 校验：去除首尾空白，允许用户输入小写 `v`，保存时统一为大写 `V`；主/次版本为 1–3 位数字，保存时去掉多余前导零。
- 小版本更新：次版本 +1，例如 `V1.0 → V1.1`。
- 大版本更新：主版本 +1，次版本归零，例如 `V1.9 → V2.0`。
- 后台提供「+0.1」「+1.0」两个快捷按钮，按钮只计算候选值并填入输入框，仍需管理员点击保存。
- 前端统一从 `useSiteStore().version` 读取，未加载时回退 `V1.0`；删除 `APP_VERSION` 作为站点版本来源。
- 页脚底部展示版本；侧栏、登录页、首页状态卡、后台首页预览同步改为读取站点版本。

### 5.4 感谢页内容校验

- `message`：去除首尾空白，最多 300 个字符；允许换行，禁止其他控制字符。
- `donors`：最多 200 个；每项去除首尾空白后长度 1–30 个字符；禁止控制字符；服务端按原顺序去重（完全相同的字符串只保留第一次出现）。
- 后台输入使用 textarea，一行一个名字；前端提交前同样去空行、去重、校验数量与长度，并显示实时计数。
- 二维码：复用 `site.Image` 链路，最大 2 MiB，仅允许 PNG/JPEG/WebP/GIF；上传/删除均幂等；公开读取带长缓存与版本参数。
- 感谢名单为空时公开页不报错：终端面板展示「名单正在整理中」占位，二维码卡仍可展示或隐藏。

### 5.5 关于平台校验

- 五个字段均为 Markdown 字符串；每个字段最多 20,000 个字符，允许换行和制表符，禁止其他控制字符。
- 保存时仅 trim 首尾空白，不压缩内部换行，保留 Markdown 结构。
- 公开页使用现有 `MarkdownView` 渲染，渲染前经过 `sanitizeHtml`；不直接使用 `v-html`。
- 后台使用 `MarkdownEditor`，主题跟随当前明暗主题；五个编辑器放在可折叠区块中，避免一次展开过长。

### 5.6 API 设计

新增公开接口：

```text
GET  /api/site/thanks       -> { message, donors, qrUrl }
GET  /api/site/thanks-qr    -> 二维码图片；未上传 404
GET  /api/site/about        -> { about, contact, privacy, terms, help }
```

新增后台接口（均要求 `site.settings.manage`）：

```text
PUT    /api/admin/site/version      body: { version }        -> SiteAdminView
PUT    /api/admin/site/thanks       body: { message, donors } -> SiteAdminView
POST   /api/admin/site/thanks-qr    multipart file           -> SiteAdminView
DELETE /api/admin/site/thanks-qr                             -> SiteAdminView
PUT    /api/admin/site/about        body: AboutContent       -> SiteAdminView
```

审计摘要：

- 修改系统版本
- 修改感谢页内容
- 更新捐赠二维码
- 移除捐赠二维码
- 修改关于平台内容

`SiteAdminView` 增加 `thanks` 与 `about`，管理页一次加载即可回填。`SitePublicView` 增加 `version`。

OpenAPI 需要新增/修改的 schema：

- `SiteVersionInput`
- `SiteThanksContent`
- `SiteThanksView`
- `SiteAboutContent`
- `SitePublicView.version`
- `SiteAdminView.thanks`、`SiteAdminView.about`
- 对应路径与响应包装

生成后同步 `apps/web/src/api/types.ts` 与 `schema.d.ts`。

### 5.7 后端服务

在 `apps/server/internal/site` 增加：

- `UpdateVersion(ctx, actorID, version) (*AdminView, error)`
- `UpdateThanks(ctx, actorID, in ThanksContent) (*AdminView, error)`
- `UploadThanksQR(ctx, actorID, r io.Reader) (*AdminView, error)`
- `DeleteThanksQR(ctx, actorID) (*AdminView, error)`
- `ThanksQR(ctx) (*Image, error)`
- `PublicThanks(ctx) (*ThanksView, error)`
- `UpdateAbout(ctx, actorID, in AboutContent) (*AdminView, error)`
- `PublicAbout(ctx) (*AboutContent, error)`

图片逻辑抽成与 Logo/favicon 相同的通用函数，或在 `image.go` 中增加 `uploadThanksImage` / `readThanksImage`；目录为 `site/thanks-qr`，最大 2 MiB。

`repository.Get` 增加零值回填：

- `SiteVersion == ""` → `V1.0`
- `isZeroThanks(Thanks)` 为真 → 默认感谢内容
- `isZeroAbout(About)` 为真 → 默认关于内容

其中：

```go
func isZeroThanks(in ThanksContent) bool {
    return strings.TrimSpace(in.Message) == "" && len(in.Donors) == 0
}

func isZeroAbout(in AboutContent) bool {
    return strings.TrimSpace(in.About) == "" &&
        strings.TrimSpace(in.Contact) == "" &&
        strings.TrimSpace(in.Privacy) == "" &&
        strings.TrimSpace(in.Terms) == "" &&
        strings.TrimSpace(in.Help) == ""
}
```

回填使用 `UpdateColumn`，不触发 `updated_at`，避免无意义地改变图片缓存版本。由于「空 = 恢复默认」是已确认语义，管理员清空全部内容后再次读取会重新得到默认值，这是预期行为，后台提示必须写清楚。

`service.view` 填充 `Version`。`Admin` 填充 `Thanks` / `About`。`PublicThanks` 生成带 `?v=<updatedAt.UnixNano()>` 的二维码 URL（仅上传后）。

### 5.8 后台管理界面

在 `AdminSiteView.vue` 增加两个 Tab，并把版本区块放进现有「页脚」Tab：

- **页脚 Tab 顶部：系统版本**
  - 当前版本只读展示
  - 输入框（`V1.0`）
  - `+0.1`、`+1.0` 快捷按钮
  - 保存按钮，调用 `updateAdminSiteVersion`
  - 校验提示：格式必须为 `V主版本.次版本`

- **感谢页 Tab**
  - 感谢文案 textarea（300 字计数）
  - 感谢名单 textarea（一行一个，显示人数与去重后数量）
  - 二维码上传卡片：预览、上传、移除、格式/大小提示（复用品牌 Tab 的样式）
  - 保存按钮；二维码上传/移除即时生效，与文案保存分离

- **关于平台 Tab**
  - 五个可折叠区块：关于平台、联系我们、隐私政策、服务条款、帮助文档
  - 每个区块一个 `MarkdownEditor`，高度约 280px
  - 顶部说明：内容支持 Markdown，公开页会自动过滤危险 HTML
  - 保存按钮，调用 `updateAdminSiteAbout`

Tab 数量增加到 9 个（品牌、外观、伙伴、题库导入、首页、页脚、感谢页、关于平台、部署）。给 TabList 增加横向滚动样式，避免窄屏溢出。

保存成功后调用 `applyMutation`，让站点 store 立即更新页脚版本；感谢页/关于平台保存后也要更新管理视图缓存。

### 5.9 公开页脚

重做 `SiteFooter.vue`，结构如下：

```text
┌──────────────────────────────────────────────────────────────┐
│ [Logo/品牌]  kapOJ                 平台        学习      支持 │
│ 一句话介绍 / 自定义说明            关于平台    题库      联系我们 │
│ ● 运行中    已运行 N 天  总访问 M   致谢名单    比赛      隐私政策 │
│                                    帮助文档    排行榜    服务条款 │
├──────────────────────────────────────────────────────────────┤
│ © kapOJ   京ICP备...   京公网安备...                  V1.0   │
└──────────────────────────────────────────────────────────────┘
```

- 品牌区复用 `AppBrand`，下方展示 `site.home.tagline`（为空时用默认宣传语）和现有 `footer.text`。
- 运行数据区展示静态「运行中」脉冲点、运行天数、访问量；**不请求 `/health`**，首页状态卡继续负责实时健康状态。这样页脚保持纯展示组件，也避免每个页面多一次健康检查请求。访问量仍受 `showVisits` 控制。
- 三组链接：
  - 平台：关于平台 `/about`、致谢名单 `/thanks`、帮助文档 `/about#help`
  - 学习：题库 `/problems`、比赛 `/contests`、排行榜 `/leaderboard`
  - 支持：联系我们 `/about#contact`、隐私政策 `/about#privacy`、服务条款 `/about#terms`
- 这些链接固定显示，页脚不请求 `/site/about`；关于页始终渲染五个锚点区块（空区块显示占位），因此不会产生死锚点。
- 底部：版权、ICP、公安备案、系统版本；ICP/公安备案保留现有链接与纯文本回退。
- 空字段不渲染分隔符；没有备案时底部只显示版权与版本。
- 响应式：桌面四区；≤960px 品牌区独占一行、链接三列；≤640px 链接两列，底部纵向排列。
- 视觉：沿用 `--kapoj-*` 变量，使用细边框、低对比网格背景、品牌色小标题、mono 字体版本号；不使用大面积高饱和渐变。
- 可访问性：链接组使用 `<nav aria-label="...">`；版本号使用 `aria-label="系统版本 V1.0"`；装饰性网格 `aria-hidden`。

### 5.10 感谢页 `/thanks`

组件拆分：

- `apps/web/src/views/ThanksView.vue`：页面数据加载、布局、二维码卡、空状态。
- `apps/web/src/components/thanks/ThanksCodeRain.vue`：Canvas 代码雨，只负责视觉。

页面结构：

```text
[THANKS // 致谢名单] 标题：感谢每一位同行者
说明文案（后台 message）

┌──────────────────────────────┐  ┌──────────────────────┐
│ 致谢终端              LIVE   │  │ 捐赠支持              │
│                              │  │  [二维码图片]         │
│  Alice      Chen             │  │  扫码支持平台继续运行  │
│    Bob        Diana          │  │  共 N 位捐赠者         │
│      Echo       Frank        │  │                      │
│  名单在面板内像代码雨落下      │  │  感谢你的关注         │
└──────────────────────────────┘  └──────────────────────┘
```

- 数据来源：`getSiteThanks()`，页面 mount 时加载；加载中显示终端骨架，失败显示重试。
- 代码雨实现：
  - Canvas 尺寸跟随容器，DPR 上限 2。
  - 按列组织名字，列宽约 110–140px；每列维护一个名字流，速度、透明度、字号略有差异。
  - 每帧用半透明背景覆盖形成拖尾；名字使用等宽字体，颜色从品牌青、浅青、紫、灰中取。
  - 名字落出底部后从顶部重新进入，循环使用名单；名单不足时重复填充。
  - 鼠标进入面板暂停，离开继续；页面不可见时暂停。
  - `prefers-reduced-motion: reduce` 时不启动 `requestAnimationFrame`，改为静态多列名单。
  - Canvas `aria-hidden="true"`；面板下方或视觉隐藏区提供完整 `<ul>` 名单，保证读屏和 SEO 可读。
- 二维码卡：
  - 有 `qrUrl` 时展示图片，`alt="捐赠二维码"`，限制最大宽度并保持比例。
  - 无二维码时隐藏图片区，显示简洁的「捐赠通道准备中」状态，不暴露后台操作提示。
  - 展示捐赠人数 `donors.length`；名单为空时显示「名单正在整理中」。
- 移动端：终端面板在上，二维码卡在下；代码雨高度约 360px；名单列表可滚动。
- 页面标题 `感谢 · 致谢名单`，路由 meta title 为「致谢名单」。

### 5.11 关于平台 `/about`

组件：`apps/web/src/views/AboutView.vue`。

- 数据来源：`getSiteAbout()`，mount 时加载；失败显示 `AppErrorState` 与重试。
- 布局：
  - 左侧 sticky 锚点导航（桌面），固定列出五个区块：关于平台、联系我们、隐私政策、服务条款、帮助文档。
  - 右侧内容区，每个区块一个 `<section :id="...">`，标题 + `MarkdownView`。
  - 移动端隐藏左侧栏，改为顶部横向滚动锚点 chips。
- 锚点与滚动：`scroll-margin-top` 预留 header 高度；可选 IntersectionObserver 高亮当前区块。
- **始终渲染五个锚点区块**，避免页脚固定链接指向不存在的锚点。某个区块内容为空时，区块仍保留标题与锚点，正文显示统一占位「该部分内容暂未完善。」；整份文档为零值时服务端会回填默认内容，因此正常情况不会出现五个空区块。
- Markdown 内容由 `sanitizeHtml` 过滤；外部链接沿用现有 sanitize 规则。
- 页面标题「关于平台」；`/about#help` 可直接跳到帮助文档。
- 页脚「帮助文档」「联系我们」「隐私政策」「服务条款」均指向对应锚点；页脚不需要请求 `/site/about` 来决定链接可见性。

### 5.12 前端 API 与 Store

`apps/web/src/api/site.ts` 新增：

```ts
getSiteThanks = () => http.get<SiteThanksView>('/site/thanks')
getSiteAbout = () => http.get<SiteAboutContent>('/site/about')
updateAdminSiteVersion = (input: SiteVersionInput) => http.put<SiteAdminView>('/admin/site/version', input)
updateAdminSiteThanks = (input: SiteThanksContent) => http.put<SiteAdminView>('/admin/site/thanks', input)
uploadAdminSiteThanksQR = (file: File) => http.postForm<SiteAdminView>('/admin/site/thanks-qr', form)
deleteAdminSiteThanksQR = () => http.delete<SiteAdminView>('/admin/site/thanks-qr')
updateAdminSiteAbout = (input: SiteAboutContent) => http.put<SiteAdminView>('/admin/site/about', input)
```

`stores/site.ts`：

- `DEFAULT_VERSION = 'V1.0'`
- `version = computed(() => config.value?.version ?? DEFAULT_VERSION)`
- 导出 `DEFAULT_THANKS` / `DEFAULT_ABOUT` 供测试和失败回退使用（与服务器默认值保持一致）。
- `setConfig` 逻辑不变，版本随 `SiteAdminView` 一起更新。

`config/app.ts`：

- 删除 `APP_VERSION`，或仅保留不再被站点版本使用的构建信息；本次以删除为准，避免双来源。
- `AppShell.vue`、`AuthLayout.vue`、`HomeView.vue`、`AdminSiteView.vue` 的版本展示改为 `useSiteStore().version`。

### 5.13 路由

在 `router/index.ts` 的 `DefaultLayout` children 中新增：

```ts
{ path: 'about', name: 'about', component: () => import('@/views/AboutView.vue'), meta: { title: '关于平台' } },
{ path: 'thanks', name: 'thanks', component: () => import('@/views/ThanksView.vue'), meta: { title: '致谢名单' } },
```

不需要登录，不需要新权限。页脚链接使用 `RouterLink`，保持 SPA 跳转。

### 5.14 安全与失败回退

- 关于平台：后台可信但公开渲染仍走 sanitize；禁止 `script`、事件属性、`javascript:` URL。
- 感谢名单：按纯文本绘制到 Canvas / `<li>`，绝不 `v-html`；名称长度和数量有上限。
- 二维码：magic bytes 校验、2 MiB 上限、仅位图格式；存储失败时删除刚写入的对象。
- 版本：严格正则校验，拒绝控制字符和超长字符串。
- 页脚：链接全部是站内静态路由，不接受后台配置外链。
- 接口失败：
  - 页脚继续使用 `DEFAULT_FOOTER` 与 `DEFAULT_VERSION`。
  - 感谢页显示错误态与重试，不影响其他页面。
  - 关于页显示错误态与重试，不影响页脚。
- 图片未上传：页脚/关于页不受影响；感谢页隐藏二维码图，显示占位状态。

### 5.15 测试

后端：

- `site/service_test.go`：版本格式与归一化、+0.1/+1.0 计算由前端负责但服务端校验边界；感谢文案/名单 trim、去重、数量与长度上限；关于平台各字段上限与零值回填；公开视图版本默认值。
- `siteapi/handler_test.go`：新接口的权限、成功响应、校验失败、审计摘要、二维码上传/删除、未上传 404。
- 图片测试复用现有 fake storage 模式，覆盖非图片、超大、空文件。

前端：

- `SiteFooter.spec.ts`：版本、三组链接、备案、运行天数、访问量开关、空字段不渲染分隔符、移动端结构（类名/顺序）。
- `ThanksView.spec.ts`：加载成功渲染文案/名单/二维码；无二维码占位；名单为空占位；接口失败重试；`prefers-reduced-motion` 下走静态名单（mock canvas）。
- `AboutView.spec.ts`：渲染五个锚点区块、空区块占位、锚点导航、Markdown 内容、接口失败重试。
- `AdminSiteView.spec.ts`：版本格式校验与快捷按钮、感谢名单解析/去重/上限、二维码上传/移除调用、关于平台保存调用。
- `stores/site.spec.ts`：`version` 回退与更新。

E2E（建议）：

- 公开页脚显示版本与关于/感谢入口。
- `/about` 五个锚点可跳转。
- `/thanks` 在减少动态效果或无 Canvas 环境下仍显示名单。
- 后台保存版本后刷新页脚立即更新。

### 5.16 实施顺序

1. 迁移 + 后端 model/dto/defaults/validate/repository/service。
2. 二维码图片上传/读取/删除。
3. OpenAPI + `pnpm gen:api` + 前端类型/API。
4. 后端 handler、路由、审计与测试。
5. 前端 store 版本单一来源，替换 `APP_VERSION`。
6. 后台「页脚」版本区块、「感谢页」「关于平台」Tab。
7. 公开页脚重做。
8. 感谢页与代码雨组件。
9. 关于平台页。
10. 单元测试、E2E、lint/build，更新开发日志。

## 6. 验收标准

- 全新数据库启动后，`GET /api/site` 返回 `version: "V1.0"`；`/site/thanks` 返回默认文案与空名单；`/site/about` 返回五段默认 Markdown。
- 后台可将版本保存为 `V1.1`，页脚、侧栏、登录页、首页状态卡、后台预览显示一致；`+0.1`/`+1.0` 计算结果正确。
- 页脚在所有 `DefaultLayout` 页面显示新布局，包含版本、关于平台、致谢名单、帮助文档、联系我们、隐私政策、服务条款入口；移动端不横向溢出。
- 后台可上传二维码并立即在感谢页显示；移除后感谢页不再显示图片且不报错。
- 后台可录入最多 200 个感谢名单；感谢页代码雨循环展示名字，名单可被读屏读取；减少动态效果时改为静态展示。
- 关于平台五个区块可分别编辑、保存；整份内容清空并保存后恢复默认内容，单个区块留空时公开页显示占位；五个锚点始终有效，Markdown 中的脚本被过滤。
- 所有后台写操作写入中文审计；无 `site.settings.manage` 的用户访问管理接口返回 403。
- 后端测试、前端单元测试、lint、build 通过；现有站点设置与页脚字段无回归。

## 7. 留给实现者的决定

- 代码雨的具体字号、列宽、颜色梯度与速度参数，以实际视觉效果为准，但必须满足暂停、隐藏页面暂停、减少动态效果降级。
- 关于平台默认 Markdown 的具体措辞，按 kapOJ 的实际定位编写，不逐字复制 Hydro。
- 后台五个 Markdown 编辑器的折叠组件选型（Accordion 或自定义 details），以现有 PrimeVue 组件和页面高度为准。
- 页脚在 640–960px 之间的列数微调，以不产生横向滚动为准。
