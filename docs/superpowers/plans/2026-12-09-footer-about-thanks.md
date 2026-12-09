# 页脚重做、系统版本、感谢页与关于平台 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现后台可维护的系统版本、感谢页、关于平台，并重做公开页脚，让页脚成为站点信息、支持入口与运行数据的统一出口。

**Architecture:** 后端继续使用单例 `site_settings`：版本用普通列，感谢/关于用 JSONB 文档，二维码复用现有图片存储链路。前端新增 `/thanks`、`/about` 两个公开页，页脚改为四区布局，后台新增三个独立设置面板。

**Tech Stack:** Go + Gin + GORM + PostgreSQL + golang-migrate；Vue 3 + PrimeVue 4 + Pinia + Vue Router + md-editor-v3；OpenAPI 生成 TypeScript 类型。

**Spec:** `docs/superpowers/specs/2026-12-09-footer-about-thanks-design.md`

## Global Constraints

- 系统版本格式为 `V<主版本>.<次版本>`，默认 `V1.0`；小版本更新次版本 +1，大版本更新主版本 +1 且次版本归零。
- 空内容 = 恢复默认：感谢页文案/名单、关于平台整份内容为零值时回填默认；后台必须提示「清空全部内容并保存，将恢复默认内容」。
- 页脚状态为静态「运行中」，不请求 `/health`；实时健康仍由首页状态卡负责。
- 关于页始终渲染五个锚点区块：关于平台、联系我们、隐私政策、服务条款、帮助文档；空区块显示「该部分内容暂未完善。」
- 感谢名单最多 200 人，每人 1–30 个字符；感谢文案最多 300 个字符；关于平台每个区块最多 20,000 个字符。
- 二维码最大 2 MiB，仅允许 PNG/JPEG/WebP/GIF，必须经过 magic bytes 校验。
- 所有后台写操作继续使用 `site.settings.manage` 权限，不新增权限。
- 关于平台 Markdown 渲染必须经过现有 `sanitizeHtml`；感谢名单只按纯文本渲染，不使用 `v-html`。
- 公开接口：`/site/thanks`、`/site/thanks-qr`、`/site/about`；后台接口：`/admin/site/version`、`/admin/site/thanks`、`/admin/site/thanks-qr`、`/admin/site/about`。
- 站点版本只有一个来源：`useSiteStore().version`；不再使用构建变量 `APP_VERSION` 作为站点版本。

## Review Focus

- 管理员清空感谢/关于内容后，保存再刷新会恢复默认；界面必须明确提示，否则用户会以为清空失败。测试见 Task 1 与 Task 8/9。
- JSONB 中 `donors: null` 与 `donors: []` 的零值判断必须字段级处理，不能直接比较结构体。测试见 Task 1。
- 代码雨在 `prefers-reduced-motion`、无 Canvas 上下文、页面隐藏或鼠标悬停时必须暂停或降级，名单仍要可读。测试见 Task 11。
- 页脚在 375px 宽度、超长备案号或自定义说明下不能横向溢出。测试见 Task 6 与 Task 14。
- 关于平台 Markdown 中的脚本、事件属性、超大内容必须被限制或过滤。测试见 Task 1、Task 13，以及现有 `MarkdownView.spec.ts`。

---

### Task 1: 后端内容模型、迁移与版本/感谢/关于服务

**Files:**
- Create: `apps/server/migrations/0008_site_version_about_thanks.up.sql`
- Create: `apps/server/migrations/0008_site_version_about_thanks.down.sql`
- Modify: `apps/server/internal/site/model.go`
- Modify: `apps/server/internal/site/dto.go`
- Modify: `apps/server/internal/site/defaults.go`
- Modify: `apps/server/internal/site/validate.go`
- Modify: `apps/server/internal/site/repository.go`
- Modify: `apps/server/internal/site/service.go`
- Test: `apps/server/internal/site/service_test.go`

**Interfaces:**
- Consumes: 现有 `Repository`、`dbtypes.JSON[T]`、`httpx.ErrValidation`。
- Produces:
  - `const DefaultSiteVersion = "V1.0"`
  - `func DefaultThanksContent() ThanksContent`
  - `func DefaultAboutContent() AboutContent`
  - `type VersionInput struct { Version string `json:"version"` }`
  - `type ThanksContent struct { Message string; Donors []string }`
  - `type ThanksView struct { Message string; Donors []string; QRURL string }`
  - `type AboutContent struct { About, Contact, Privacy, Terms, Help string }`
  - `func (s *Service) UpdateVersion(ctx context.Context, actorID int64, in VersionInput) (*AdminView, error)`
  - `func (s *Service) UpdateThanks(ctx context.Context, actorID int64, in ThanksContent) (*AdminView, error)`
  - `func (s *Service) UpdateAbout(ctx context.Context, actorID int64, in AboutContent) (*AdminView, error)`
  - `func (s *Service) PublicThanks(ctx context.Context) (*ThanksView, error)`
  - `func (s *Service) PublicAbout(ctx context.Context) (*AboutContent, error)`
  - `PublicView.Version string`；`AdminView.Thanks ThanksView`；`AdminView.About AboutContent`

- [ ] **Step 1: 写失败测试**

在 `apps/server/internal/site/service_test.go` 增加（测试文件需要新增 `fmt` 导入）：

```go
func TestSiteVersionDefaultsAndNormalization(t *testing.T) {
    svc, _, _ := newSite(t)
    ctx := context.Background()

    public, err := svc.Public(ctx)
    require.NoError(t, err)
    assert.Equal(t, "V1.0", public.Version)

    view, err := svc.UpdateVersion(ctx, 1, site.VersionInput{Version: " v1.9 "})
    require.NoError(t, err)
    assert.Equal(t, "V1.9", view.Version)

    view, err = svc.UpdateVersion(ctx, 1, site.VersionInput{Version: "V01.02"})
    require.NoError(t, err)
    assert.Equal(t, "V1.2", view.Version)

    for _, bad := range []string{"", "1.0", "V1", "V1.0.0", "V1000.0", "V1.x"} {
        _, err := svc.UpdateVersion(ctx, 1, site.VersionInput{Version: bad})
        assertCode(t, err, 40001)
    }
}

func TestSiteThanksDefaultsAndValidation(t *testing.T) {
    svc, _, _ := newSite(t)
    ctx := context.Background()

    public, err := svc.PublicThanks(ctx)
    require.NoError(t, err)
    assert.Equal(t, site.DefaultThanksContent().Message, public.Message)
    assert.Empty(t, public.Donors)

    view, err := svc.UpdateThanks(ctx, 1, site.ThanksContent{
        Message: "  感谢大家  ",
        Donors:  []string{" Alice ", "", "Bob", "Alice"},
    })
    require.NoError(t, err)
    assert.Equal(t, "感谢大家", view.Thanks.Message)
    assert.Equal(t, []string{"Alice", "Bob"}, view.Thanks.Donors)

    tooMany := make([]string, 201)
    for i := range tooMany { tooMany[i] = fmt.Sprintf("user%d", i) }
    _, err = svc.UpdateThanks(ctx, 1, site.ThanksContent{Donors: tooMany})
    assertCode(t, err, 40001)
    _, err = svc.UpdateThanks(ctx, 1, site.ThanksContent{Donors: []string{strings.Repeat("名", 31)}})
    assertCode(t, err, 40001)
    _, err = svc.UpdateThanks(ctx, 1, site.ThanksContent{Message: strings.Repeat("感", 301)})
    assertCode(t, err, 40001)
}

func TestSiteAboutDefaultsAndValidation(t *testing.T) {
    svc, _, _ := newSite(t)
    ctx := context.Background()

    public, err := svc.PublicAbout(ctx)
    require.NoError(t, err)
    assert.Contains(t, public.About, "kapOJ")
    assert.NotEmpty(t, public.Contact)
    assert.NotEmpty(t, public.Privacy)
    assert.NotEmpty(t, public.Terms)
    assert.NotEmpty(t, public.Help)

    view, err := svc.UpdateAbout(ctx, 1, site.AboutContent{
        About:   "  关于  \n\n第二段  ",
        Contact: "联系",
        Privacy: "隐私",
        Terms:   "条款",
        Help:    "帮助",
    })
    require.NoError(t, err)
    assert.Equal(t, "关于  \n\n第二段", view.About.About)

    _, err = svc.UpdateAbout(ctx, 1, site.AboutContent{About: strings.Repeat("长", 20001)})
    assertCode(t, err, 40001)
}

func TestSiteEmptyContentRestoresDefaults(t *testing.T) {
    svc, repo, _ := newSite(t)
    ctx := context.Background()

    _, err := svc.UpdateThanks(ctx, 1, site.ThanksContent{Message: "", Donors: nil})
    require.NoError(t, err)
    stored, err := repo.Get(ctx)
    require.NoError(t, err)
    assert.Equal(t, site.DefaultThanksContent(), stored.Thanks.Data)

    _, err = svc.UpdateThanks(ctx, 1, site.ThanksContent{Message: "", Donors: []string{}})
    require.NoError(t, err)
    stored, err = repo.Get(ctx)
    require.NoError(t, err)
    assert.Equal(t, site.DefaultThanksContent(), stored.Thanks.Data)

    _, err = svc.UpdateAbout(ctx, 1, site.AboutContent{})
    require.NoError(t, err)
    stored, err = repo.Get(ctx)
    require.NoError(t, err)
    assert.Equal(t, site.DefaultAboutContent(), stored.About.Data)
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/site -run 'TestSite(Version|Thanks|About|EmptyContent)' -v`

Expected: FAIL，提示 `UpdateVersion`、`PublicThanks`、`site.VersionInput` 等未定义。

- [ ] **Step 3: 写迁移**

`0008_site_version_about_thanks.up.sql`：

```sql
ALTER TABLE public.site_settings
    ADD COLUMN site_version varchar(20) NOT NULL DEFAULT 'V1.0',
    ADD COLUMN thanks_qr_key varchar(255) NOT NULL DEFAULT '',
    ADD COLUMN thanks_qr_content_type varchar(100) NOT NULL DEFAULT '',
    ADD COLUMN thanks_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN about_json jsonb NOT NULL DEFAULT '{}'::jsonb;
```

`0008_site_version_about_thanks.down.sql`：

```sql
ALTER TABLE public.site_settings
    DROP COLUMN IF EXISTS about_json,
    DROP COLUMN IF EXISTS thanks_json,
    DROP COLUMN IF EXISTS thanks_qr_content_type,
    DROP COLUMN IF EXISTS thanks_qr_key,
    DROP COLUMN IF EXISTS site_version;
```

- [ ] **Step 4: 增加 Go 类型与默认值**

`model.go` 的 `Settings` 增加：

```go
SiteVersion         string                      `gorm:"column:site_version;size:20;not null;default:'V1.0'"`
ThanksQRKey         string                      `gorm:"column:thanks_qr_key;size:255;not null;default:''"`
ThanksQRContentType string                      `gorm:"column:thanks_qr_content_type;size:100;not null;default:''"`
Thanks              dbtypes.JSON[ThanksContent] `gorm:"column:thanks_json;type:jsonb;not null;default:'{}'"`
About               dbtypes.JSON[AboutContent]  `gorm:"column:about_json;type:jsonb;not null;default:'{}'"`
```

`dto.go` 增加 `VersionInput`、`ThanksContent`、`ThanksView`、`AboutContent`；`PublicView` 增加 `Version string \`json:"version"\``；`AdminView` 增加 `Thanks ThanksView \`json:"thanks"\`` 与 `About AboutContent \`json:"about"\``。

`defaults.go` 增加：

```go
const DefaultSiteVersion = "V1.0"

func DefaultThanksContent() ThanksContent {
    return ThanksContent{
        Message: "感谢每一位愿意支持 kapOJ 的人。你们的帮助，让这个平台可以继续运转、继续变好。",
        Donors:  []string{},
    }
}

func DefaultAboutContent() AboutContent {
    return AboutContent{
        About: `## 关于 kapOJ

kapOJ 是一个面向算法学习与竞赛训练的在线评测平台。我们提供题库、比赛、排行榜、学习路线与成长记录，帮助你把每一次练习变成可见的进步。

平台仍在持续建设，欢迎通过页脚的联系方式提出建议。`,
        Contact: `## 联系我们

如果你在使用过程中遇到问题，或有功能建议、合作意向，欢迎通过页脚公布的联系方式与我们联系。

提交问题时，请尽量附上账号、页面地址、操作步骤和错误截图，方便我们定位。`,
        Privacy: `## 隐私政策

我们只收集运行服务所必需的信息，包括账号信息、登录状态、提交记录与必要的访问日志。

这些信息用于提供评测、比赛、排行榜与账号安全服务，不会用于与平台服务无关的用途。密码等敏感信息会以不可逆方式存储。`,
        Terms: `## 服务条款

使用 kapOJ 即表示你同意遵守本条款及平台公布的各项规则。

请合理使用平台资源，不要进行干扰服务、批量爬取、账号共享、发布违法或侵权内容等滥用行为。对于违规行为，平台有权限制或终止相关账号的使用。`,
        Help: `## 帮助文档

### 评测状态

- Accepted：程序输出与标准答案一致。
- Wrong Answer：输出与标准答案不一致。
- Time Limit Exceeded：运行时间超过限制。
- Memory Limit Exceeded：运行内存超过限制。
- Runtime Error：运行时错误。
- Compile Error：编译失败。

### 比赛与提交

不同比赛可能采用 ICPC、IOI 或 OI 赛制，具体提交与排名规则以比赛页面说明为准。`,
    }
}
```

`ensureSettings` 增加 `SiteVersion: DefaultSiteVersion`、`Thanks: dbtypes.JSON[ThanksContent]{Data: DefaultThanksContent()}`、`About: dbtypes.JSON[AboutContent]{Data: DefaultAboutContent()}`。

- [ ] **Step 5: 增加校验与零值判断**

`validate.go` 增加：

```go
const (
    maxThanksMessageLen = 300
    maxThanksDonors     = 200
    maxDonorNameLen     = 30
    maxAboutSectionLen  = 20000
)

var versionPattern = regexp.MustCompile(`^[Vv](\d{1,3})\.(\d{1,3})$`)

func normalizeVersion(raw string) (string, error) {
    raw = strings.TrimSpace(raw)
    m := versionPattern.FindStringSubmatch(raw)
    if m == nil {
        return "", httpx.ErrValidation("系统版本格式必须为 V主版本.次版本，例如 V1.0")
    }
    major, _ := strconv.Atoi(m[1])
    minor, _ := strconv.Atoi(m[2])
    return fmt.Sprintf("V%d.%d", major, minor), nil
}

func validateThanks(in *ThanksContent) error {
    in.Message = strings.TrimSpace(in.Message)
    if err := requireMax("感谢文案", in.Message, maxThanksMessageLen, true); err != nil {
        return err
    }
    if len(in.Donors) > maxThanksDonors {
        return httpx.ErrValidation(fmt.Sprintf("感谢名单最多 %d 人", maxThanksDonors))
    }
    seen := make(map[string]struct{}, len(in.Donors))
    out := make([]string, 0, len(in.Donors))
    for i, name := range in.Donors {
        name = strings.TrimSpace(name)
        if name == "" {
            continue
        }
        if err := requireText(fmt.Sprintf("第 %d 位感谢人员", i+1), name, 1, maxDonorNameLen); err != nil {
            return err
        }
        if _, ok := seen[name]; ok {
            continue
        }
        seen[name] = struct{}{}
        out = append(out, name)
    }
    in.Donors = out
    return nil
}

func validateAbout(in *AboutContent) error {
    in.About = strings.TrimSpace(in.About)
    in.Contact = strings.TrimSpace(in.Contact)
    in.Privacy = strings.TrimSpace(in.Privacy)
    in.Terms = strings.TrimSpace(in.Terms)
    in.Help = strings.TrimSpace(in.Help)
    for label, value := range map[string]string{
        "关于平台": in.About, "联系我们": in.Contact, "隐私政策": in.Privacy,
        "服务条款": in.Terms, "帮助文档": in.Help,
    } {
        if err := requireMax(label, value, maxAboutSectionLen, true); err != nil {
            return err
        }
    }
    return nil
}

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

- [ ] **Step 6: 增加仓库回填与更新列**

`repository.go` 的 `Get` 在 home 回填之后增加：

```go
if settings.SiteVersion == "" {
    settings.SiteVersion = DefaultSiteVersion
    if err := tx.Model(&Settings{}).Where("id = ?", settingsID).
        UpdateColumn("site_version", settings.SiteVersion).Error; err != nil {
        return err
    }
}
if isZeroThanks(settings.Thanks.Data) {
    settings.Thanks = dbtypes.JSON[ThanksContent]{Data: DefaultThanksContent()}
    if err := tx.Model(&Settings{}).Where("id = ?", settingsID).
        UpdateColumn("thanks_json", settings.Thanks).Error; err != nil {
        return err
    }
}
if isZeroAbout(settings.About.Data) {
    settings.About = dbtypes.JSON[AboutContent]{Data: DefaultAboutContent()}
    if err := tx.Model(&Settings{}).Where("id = ?", settingsID).
        UpdateColumn("about_json", settings.About).Error; err != nil {
        return err
    }
}
```

`Update` 的 `Updates` map 增加：

```go
"site_version":           settings.SiteVersion,
"thanks_qr_key":          settings.ThanksQRKey,
"thanks_qr_content_type": settings.ThanksQRContentType,
"thanks_json":            settings.Thanks,
"about_json":             settings.About,
```

- [ ] **Step 7: 增加服务方法**

`service.go` 增加：

```go
func (s *Service) UpdateVersion(ctx context.Context, actorID int64, in VersionInput) (*AdminView, error) {
    version, err := normalizeVersion(in.Version)
    if err != nil {
        return nil, err
    }
    settings, err := s.repo.Get(ctx)
    if err != nil {
        return nil, err
    }
    settings.SiteVersion = version
    settings.UpdatedBy = actorID
    if err := s.repo.Update(ctx, settings); err != nil {
        return nil, err
    }
    return s.Admin(ctx)
}

func (s *Service) UpdateThanks(ctx context.Context, actorID int64, in ThanksContent) (*AdminView, error) {
    if err := validateThanks(&in); err != nil {
        return nil, err
    }
    settings, err := s.repo.Get(ctx)
    if err != nil {
        return nil, err
    }
    settings.Thanks = dbtypes.JSON[ThanksContent]{Data: in}
    settings.UpdatedBy = actorID
    if err := s.repo.Update(ctx, settings); err != nil {
        return nil, err
    }
    return s.Admin(ctx)
}

func (s *Service) UpdateAbout(ctx context.Context, actorID int64, in AboutContent) (*AdminView, error) {
    if err := validateAbout(&in); err != nil {
        return nil, err
    }
    settings, err := s.repo.Get(ctx)
    if err != nil {
        return nil, err
    }
    settings.About = dbtypes.JSON[AboutContent]{Data: in}
    settings.UpdatedBy = actorID
    if err := s.repo.Update(ctx, settings); err != nil {
        return nil, err
    }
    return s.Admin(ctx)
}

func (s *Service) PublicThanks(ctx context.Context) (*ThanksView, error) {
    settings, err := s.repo.Get(ctx)
    if err != nil {
        return nil, err
    }
    return s.thanksView(settings), nil
}

func (s *Service) PublicAbout(ctx context.Context) (*AboutContent, error) {
    settings, err := s.repo.Get(ctx)
    if err != nil {
        return nil, err
    }
    about := settings.About.Data
    if isZeroAbout(about) {
        about = DefaultAboutContent()
    }
    return &about, nil
}

func (s *Service) thanksView(settings *Settings) *ThanksView {
    content := settings.Thanks.Data
    if isZeroThanks(content) {
        content = DefaultThanksContent()
    }
    view := &ThanksView{Message: content.Message, Donors: content.Donors}
    if settings.ThanksQRKey != "" {
        view.QRURL = fmt.Sprintf("/api/site/thanks-qr?v=%d", settings.UpdatedAt.UnixNano())
    }
    return view
}
```

`view` 增加 `Version: settings.SiteVersion`（空时回退 `DefaultSiteVersion`）；`Admin` 增加 `Thanks: *s.thanksView(settings)` 和 `About: settings.About.Data`（零值时用默认）。

- [ ] **Step 8: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/site -run 'TestSite(Version|Thanks|About|EmptyContent)' -v`

Expected: PASS。

- [ ] **Step 9: 提交**

```bash
git add apps/server/migrations/0008_site_version_about_thanks.up.sql \
  apps/server/migrations/0008_site_version_about_thanks.down.sql \
  apps/server/internal/site
git commit -m "feat(site): add version, thanks and about settings"
```

---

### Task 2: 后端感谢二维码图片生命周期

**Files:**
- Modify: `apps/server/internal/site/image.go`
- Test: `apps/server/internal/site/service_test.go`

**Interfaces:**
- Consumes: Task 1 的 `Settings.ThanksQRKey`、`Settings.ThanksQRContentType`、`ThanksView.QRURL`。
- Produces:
  - `func (s *Service) UploadThanksQR(ctx context.Context, actorID int64, r io.Reader) (*AdminView, error)`
  - `func (s *Service) DeleteThanksQR(ctx context.Context, actorID int64) (*AdminView, error)`
  - `func (s *Service) ThanksQR(ctx context.Context) (*Image, error)`
  - 内部 `imageKind` 枚举：`imageLogo`、`imageFavicon`、`imageThanksQR`

- [ ] **Step 1: 写失败测试**

在 `service_test.go` 增加：

```go
func TestSiteThanksQRLifecycle(t *testing.T) {
    svc, repo, store := newSite(t)
    ctx := context.Background()
    png := pngBytes(t)

    view, err := svc.UploadThanksQR(ctx, 1, bytes.NewReader(png))
    require.NoError(t, err)
    assert.Contains(t, view.Thanks.QRURL, "/api/site/thanks-qr?v=")
    oldURL := view.Thanks.QRURL

    settings, err := repo.Get(ctx)
    require.NoError(t, err)
    oldKey := settings.ThanksQRKey

    img, err := svc.ThanksQR(ctx)
    require.NoError(t, err)
    assert.Equal(t, "image/png", img.ContentType)
    assert.Equal(t, png, img.Data)

    view, err = svc.UploadThanksQR(ctx, 1, bytes.NewReader(png))
    require.NoError(t, err)
    assert.NotEqual(t, oldURL, view.Thanks.QRURL)
    _, err = store.Open(ctx, oldKey)
    assert.ErrorIs(t, err, storage.ErrNotFound)

    view, err = svc.DeleteThanksQR(ctx, 1)
    require.NoError(t, err)
    assert.Empty(t, view.Thanks.QRURL)
    _, err = svc.ThanksQR(ctx)
    assert.ErrorIs(t, err, site.ErrNotFound)
}

func TestSiteThanksQRRejectsNonImage(t *testing.T) {
    svc, _, _ := newSite(t)
    _, err := svc.UploadThanksQR(context.Background(), 1, bytes.NewBufferString("<svg/>"))
    assertCode(t, err, 40001)
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/site -run 'TestSiteThanksQR' -v`

Expected: FAIL，方法未定义。

- [ ] **Step 3: 重构 image.go 为 kind 枚举**

把现有 `uploadImage(..., favicon bool)` / `deleteImage(..., favicon bool)` / `readImage(..., favicon bool)` 改为接受 `imageKind`：

```go
type imageKind int

const (
    imageLogo imageKind = iota
    imageFavicon
    imageThanksQR
)

const (
    maxLogoBytes     = 2 << 20
    maxFaviconBytes  = 1 << 20
    maxThanksQRBytes = 2 << 20
    logoDir          = "site/logo"
    faviconDir       = "site/favicon"
    thanksQRDir      = "site/thanks-qr"
)
```

增加 `specFor(kind)` 返回 `dir`、`label`、`maxBytes`；增加 `imageKey(settings, kind)`、`setImage(settings, kind, key, contentType)`、`clearImage(settings, kind)`。`UploadLogo` / `UploadFavicon` / `UploadThanksQR` 分别调用对应 kind；`Logo` / `Favicon` / `ThanksQR` 同理；`DeleteLogo` / `DeleteFavicon` / `DeleteThanksQR` 同理。

`byteLimitLabel` 改为按 maxBytes 返回 `"1 MiB"` 或 `"2 MiB"`。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/site -run 'TestSite(ThanksQR|Logo|RejectsNonImage)' -v`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/site/image.go apps/server/internal/site/service_test.go
git commit -m "feat(site): add thanks QR image lifecycle"
```

---

### Task 3: 后端公开/管理 HTTP 接口与审计

**Files:**
- Modify: `apps/server/internal/siteapi/handler.go`
- Test: `apps/server/internal/siteapi/handler_test.go`

**Interfaces:**
- Consumes: Task 1/2 的 service 方法。
- Produces:
  - 公开：`GET /api/site/thanks`、`GET /api/site/thanks-qr`、`GET /api/site/about`
  - 管理：`PUT /api/admin/site/version`、`PUT /api/admin/site/thanks`、`PUT /api/admin/site/about`、`POST /api/admin/site/thanks-qr`、`DELETE /api/admin/site/thanks-qr`
  - 审计摘要：`修改系统版本`、`修改感谢页内容`、`更新捐赠二维码`、`移除捐赠二维码`、`修改关于平台内容`

- [ ] **Step 1: 写失败测试**

在 `handler_test.go` 增加：

```go
func TestSiteVersionHTTP(t *testing.T) {
    f := newSiteFx(t)
    _, resp := f.do(http.MethodGet, "/api/site", "", nil)
    assert.Equal(t, "V1.0", resp["data"].(map[string]any)["version"])

    userToken := f.tokenForRole(t, "site_user", nil)
    w, _ := f.do(http.MethodPut, "/api/admin/site/version", userToken, map[string]string{"version": "V1.1"})
    assert.Equal(t, http.StatusForbidden, w.Code)

    manager := f.tokenForRole(t, "site_manager", []string{"site.settings.manage"})
    w, resp = f.do(http.MethodPut, "/api/admin/site/version", manager, map[string]string{"version": "v1.1"})
    require.Equal(t, http.StatusOK, w.Code, w.Body.String())
    assert.Equal(t, "V1.1", resp["data"].(map[string]any)["version"])

    _, public := f.do(http.MethodGet, "/api/site", "", nil)
    assert.Equal(t, "V1.1", public["data"].(map[string]any)["version"])

    w, _ = f.do(http.MethodPut, "/api/admin/site/version", manager, map[string]string{"version": "1.1"})
    assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSiteThanksHTTP(t *testing.T) {
    f := newSiteFx(t)
    _, resp := f.do(http.MethodGet, "/api/site/thanks", "", nil)
    data := resp["data"].(map[string]any)
    assert.NotEmpty(t, data["message"])
    assert.Empty(t, data["donors"])

    manager := f.tokenForRole(t, "site_manager", []string{"site.settings.manage"})
    w, resp := f.do(http.MethodPut, "/api/admin/site/thanks", manager, map[string]any{
        "message": "感谢大家", "donors": []string{" Alice ", "Bob", "Alice"},
    })
    require.Equal(t, http.StatusOK, w.Code, w.Body.String())
    assert.Equal(t, []any{"Alice", "Bob"}, resp["data"].(map[string]any)["thanks"].(map[string]any)["donors"])

    _, public := f.do(http.MethodGet, "/api/site/thanks", "", nil)
    assert.Equal(t, "感谢大家", public["data"].(map[string]any)["message"])

    var audit rbac.AdminAuditLog
    require.NoError(t, f.db.Where("action = ? AND target_type = ? AND summary = ?",
        "site.settings.manage", "site_settings", "修改感谢页内容").Order("id DESC").First(&audit).Error)
    assert.NotZero(t, audit.ActorID)
}

func TestSiteAboutHTTP(t *testing.T) {
    f := newSiteFx(t)
    _, resp := f.do(http.MethodGet, "/api/site/about", "", nil)
    assert.Contains(t, resp["data"].(map[string]any)["about"], "kapOJ")

    manager := f.tokenForRole(t, "site_manager", []string{"site.settings.manage"})
    w, resp := f.do(http.MethodPut, "/api/admin/site/about", manager, map[string]string{
        "about": "关于", "contact": "联系", "privacy": "隐私", "terms": "条款", "help": "帮助",
    })
    require.Equal(t, http.StatusOK, w.Code, w.Body.String())
    assert.Equal(t, "关于", resp["data"].(map[string]any)["about"].(map[string]any)["about"])

    _, public := f.do(http.MethodGet, "/api/site/about", "", nil)
    assert.Equal(t, "联系", public["data"].(map[string]any)["contact"])
}

func TestSiteThanksQRHTTP(t *testing.T) {
    f := newSiteFx(t)
    manager := f.tokenForRole(t, "site_manager", []string{"site.settings.manage"})

    w, resp := f.multipart("/api/admin/site/thanks-qr", manager, pngBytes(t))
    require.Equal(t, http.StatusOK, w.Code, w.Body.String())
    qrURL := resp["data"].(map[string]any)["thanks"].(map[string]any)["qrUrl"].(string)
    assert.Contains(t, qrURL, "/api/site/thanks-qr")

    w, _ = f.do(http.MethodGet, qrURL, "", nil)
    assert.Equal(t, http.StatusOK, w.Code)

    w, _ = f.do(http.MethodDelete, "/api/admin/site/thanks-qr", manager, nil)
    require.Equal(t, http.StatusOK, w.Code)
    w, _ = f.do(http.MethodGet, qrURL, "", nil)
    assert.Equal(t, http.StatusNotFound, w.Code)
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd apps/server && go test ./internal/siteapi -run 'TestSite(Version|Thanks|About)' -v`

Expected: FAIL，路由 404 或字段缺失。

- [ ] **Step 3: 注册路由与 handler**

在 `RegisterRoutes` 增加：

```go
public.GET("/site/thanks", h.getThanks)
public.GET("/site/thanks-qr", h.thanksQR)
public.GET("/site/about", h.getAbout)

api.PUT("/admin/site/version", admin(h.updateVersion)...)
api.PUT("/admin/site/thanks", admin(h.updateThanks)...)
api.PUT("/admin/site/about", admin(h.updateAbout)...)
api.DELETE("/admin/site/thanks-qr", admin(h.deleteThanksQR)...)

uploads.POST("/admin/site/thanks-qr", admin(h.uploadThanksQR)...)
```

实现 handler：

- `getThanks`：`svc.PublicThanks`，`httpx.OK`。
- `getAbout`：`svc.PublicAbout`，`httpx.OK`。
- `updateVersion`：`BindJSON[site.VersionInput]`，`svc.UpdateVersion`，审计 `rbac.AuditTargetSiteSettings` + `修改系统版本`。
- `updateThanks`：`BindJSON[site.ThanksContent]`，`svc.UpdateThanks`，审计 `site_settings` + `修改感谢页内容`。
- `updateAbout`：`BindJSON[site.AboutContent]`，`svc.UpdateAbout`，审计 `site_settings` + `修改关于平台内容`。
- `uploadThanksQR`：复用 `uploadImage` 的 `c.FormFile("file")`、open、`svc.UploadThanksQR`，审计 `rbac.AuditTargetSiteAsset` + `更新捐赠二维码`。
- `deleteThanksQR`：`svc.DeleteThanksQR`，审计 `site_asset` + `移除捐赠二维码`。
- `thanksQR`：`svc.ThanksQR`，`ErrNotFound` 映射 404，响应 `Cache-Control: public, max-age=31536000, immutable`。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd apps/server && go test ./internal/siteapi -run 'TestSite(Version|Thanks|About|WriteAudit|UploadAndVisit)' -v`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/server/internal/siteapi
git commit -m "feat(site): expose version, thanks and about APIs"
```

---

### Task 4: OpenAPI、生成类型、前端 API 客户端与测试工厂

**Files:**
- Modify: `packages/api/openapi.yaml`
- Modify: `apps/web/src/api/schema.d.ts`（生成）
- Modify: `apps/web/src/api/types.ts`
- Modify: `apps/web/src/api/site.ts`
- Modify: `apps/web/src/stores/site.spec.ts`
- Modify: `apps/web/src/components/layout/AppBrand.spec.ts`
- Modify: `apps/web/src/components/layout/SiteFooter.spec.ts`
- Modify: `apps/web/src/views/HomeView.spec.ts`
- Modify: `apps/web/src/views/AdminSiteView.spec.ts`

**Interfaces:**
- Consumes: Task 3 的 HTTP 契约。
- Produces:
  - `SiteVersionInput`、`SiteThanksContent`、`SiteThanksView`、`SiteAboutContent` 类型
  - `getSiteThanks()`、`getSiteAbout()`
  - `updateAdminSiteVersion(input)`、`updateAdminSiteThanks(input)`、`updateAdminSiteAbout(input)`
  - `uploadAdminSiteThanksQR(file)`、`deleteAdminSiteThanksQR()`

- [ ] **Step 1: 更新 OpenAPI**

在 `packages/api/openapi.yaml` 增加：

```yaml
SiteVersionInput:
  type: object
  required: [version]
  properties:
    version:
      type: string
      maxLength: 20
      pattern: '^[Vv][0-9]{1,3}\\.[0-9]{1,3}$'

SiteThanksContent:
  type: object
  required: [message, donors]
  properties:
    message: { type: string, maxLength: 300 }
    donors:
      type: array
      maxItems: 200
      items: { type: string, minLength: 1, maxLength: 30 }

SiteThanksView:
  type: object
  required: [message, donors, qrUrl]
  properties:
    message: { type: string, maxLength: 300 }
    donors:
      type: array
      maxItems: 200
      items: { type: string, minLength: 1, maxLength: 30 }
    qrUrl: { type: string, description: 空表示未上传 }

SiteAboutContent:
  type: object
  required: [about, contact, privacy, terms, help]
  properties:
    about: { type: string, maxLength: 20000 }
    contact: { type: string, maxLength: 20000 }
    privacy: { type: string, maxLength: 20000 }
    terms: { type: string, maxLength: 20000 }
    help: { type: string, maxLength: 20000 }

SiteThanksResponse:
  allOf:
    - $ref: '#/components/schemas/Envelope'
    - type: object
      required: [data]
      properties:
        data: { $ref: '#/components/schemas/SiteThanksView' }

SiteAboutResponse:
  allOf:
    - $ref: '#/components/schemas/Envelope'
    - type: object
      required: [data]
      properties:
        data: { $ref: '#/components/schemas/SiteAboutContent' }
```

修改：

- `SitePublicView.required` 增加 `version`，并增加 `version: { type: string, description: 系统版本，例如 V1.0 }`。
- `SiteAdminView` 的 allOf 第二段增加 `thanks`、`about` 属性并加入 `required`。
- 增加公开路径 `/site/thanks`、`/site/thanks-qr`、`/site/about`。
- 增加管理路径 `/admin/site/version`、`/admin/site/thanks`、`/admin/site/about`、`/admin/site/thanks-qr`（POST/DELETE）。
- `/site/thanks-qr` 响应与 `/site/logo` 相同的图片 content types 与 404。
- `/admin/site/thanks-qr` POST 使用 `multipart/form-data`，字段 `file`。

- [ ] **Step 2: 生成类型并确认工厂缺字段**

Run: `corepack pnpm gen:api`

在 `apps/web/src/api/types.ts` 增加：

```ts
export type SiteVersionInput = Schemas['SiteVersionInput']
export type SiteThanksContent = Schemas['SiteThanksContent']
export type SiteThanksView = Schemas['SiteThanksView']
export type SiteAboutContent = Schemas['SiteAboutContent']
```

Run: `corepack pnpm --filter web exec vue-tsc -b --pretty false`

Expected: FAIL，提示 `SitePublicView` 缺少 `version`、`SiteAdminView` 缺少 `thanks/about` 等。

- [ ] **Step 3: 增加前端 API 客户端**

在 `apps/web/src/api/site.ts` 增加：

```ts
export const getSiteThanks = () => http.get<SiteThanksView>('/site/thanks')
export const getSiteAbout = () => http.get<SiteAboutContent>('/site/about')
export const updateAdminSiteVersion = (input: SiteVersionInput) =>
  http.put<SiteAdminView>('/admin/site/version', input)
export const updateAdminSiteThanks = (input: SiteThanksContent) =>
  http.put<SiteAdminView>('/admin/site/thanks', input)
export const updateAdminSiteAbout = (input: SiteAboutContent) =>
  http.put<SiteAdminView>('/admin/site/about', input)
export const uploadAdminSiteThanksQR = (file: File) => {
  const form = new FormData()
  form.append('file', file)
  return http.postForm<SiteAdminView>('/admin/site/thanks-qr', form)
}
export const deleteAdminSiteThanksQR = () =>
  http.delete<SiteAdminView>('/admin/site/thanks-qr')
```

- [ ] **Step 4: 更新测试工厂**

在以下文件的 `SitePublicView` 工厂增加 `version: 'V1.0'`：

- `apps/web/src/stores/site.spec.ts`
- `apps/web/src/components/layout/AppBrand.spec.ts`
- `apps/web/src/components/layout/SiteFooter.spec.ts`
- `apps/web/src/views/HomeView.spec.ts`

在 `apps/web/src/views/AdminSiteView.spec.ts` 的 `siteView` 工厂增加：

```ts
version: 'V1.0',
thanks: { message: '感谢大家', donors: ['Alice'], qrUrl: '' },
about: { about: '关于', contact: '联系', privacy: '隐私', terms: '条款', help: '帮助' },
```

- [ ] **Step 5: 运行类型检查确认通过**

Run: `corepack pnpm --filter web exec vue-tsc -b --pretty false`

Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add packages/api/openapi.yaml apps/web/src/api apps/web/src/stores/site.spec.ts \
  apps/web/src/components/layout/AppBrand.spec.ts apps/web/src/components/layout/SiteFooter.spec.ts \
  apps/web/src/views/HomeView.spec.ts apps/web/src/views/AdminSiteView.spec.ts
git commit -m "feat(api): add site version thanks and about contracts"
```

---

### Task 5: 站点版本单一来源与全局展示替换

**Files:**
- Modify: `apps/web/src/stores/site.ts`
- Modify: `apps/web/src/stores/site.spec.ts`
- Delete: `apps/web/src/config/app.ts`
- Modify: `apps/web/src/components/layout/AppShell.vue`
- Modify: `apps/web/src/components/auth/AuthLayout.vue`
- Modify: `apps/web/src/views/HomeView.vue`
- Modify: `apps/web/src/views/HomeView.spec.ts`
- Modify: `apps/web/src/views/AdminSiteView.vue`

**Interfaces:**
- Consumes: Task 4 的 `SitePublicView.version`。
- Produces: `useSiteStore().version`；`DEFAULT_VERSION = 'V1.0'`。

- [ ] **Step 1: 写失败测试**

在 `apps/web/src/stores/site.spec.ts` 增加：

```ts
it('exposes the site version from the public config', async () => {
  siteApi.getSite.mockResolvedValue(siteView({ version: 'V1.2' }))
  const store = useSiteStore()
  expect(store.version).toBe('V1.0')
  await store.ensureLoaded()
  expect(store.version).toBe('V1.2')
})
```

在 `apps/web/src/views/HomeView.spec.ts` 把 `expect(wrapper.text()).toContain('M4-C')` 改为：

```ts
expect(wrapper.text()).toContain('V1.0')
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/stores/site.spec.ts src/views/HomeView.spec.ts`

Expected: FAIL，`store.version` 不存在、HomeView 仍显示 `M4-C`。

- [ ] **Step 3: 实现 store 版本**

`apps/web/src/stores/site.ts` 增加：

```ts
export const DEFAULT_VERSION = 'V1.0'

const version = computed(() => config.value?.version ?? DEFAULT_VERSION)
```

并在 store 返回值中导出 `version`。

- [ ] **Step 4: 替换所有 APP_VERSION**

- 删除 `apps/web/src/config/app.ts`。
- `AppShell.vue`：移除 `APP_VERSION` import，改为 `const site = useSiteStore()`，`sidebarVersion` 默认值改为 `''`，模板使用 `props.sidebarVersion || site.version`。
- `AuthLayout.vue`：移除 `APP_VERSION` import，增加 `const site = useSiteStore()`，模板使用 `site.version`。
- `HomeView.vue`：移除 `APP_VERSION` import，模板使用 `site.version`。
- `AdminSiteView.vue`：移除 `APP_VERSION` import，首页预览使用 `site.version`。

Run: `rg "APP_VERSION|config/app" apps/web/src`

Expected: 无输出。

- [ ] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/stores/site.spec.ts src/views/HomeView.spec.ts src/components/layout/AppShell.spec.ts`

Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add apps/web/src/stores/site.ts apps/web/src/stores/site.spec.ts \
  apps/web/src/components/layout/AppShell.vue apps/web/src/components/auth/AuthLayout.vue \
  apps/web/src/views/HomeView.vue apps/web/src/views/HomeView.spec.ts \
  apps/web/src/views/AdminSiteView.vue
git rm apps/web/src/config/app.ts
git commit -m "feat(web): use site setting as the single version source"
```

---

### Task 6: 公开页脚四区重做

**Files:**
- Modify: `apps/web/src/components/layout/SiteFooter.vue`
- Modify: `apps/web/src/components/layout/SiteFooter.spec.ts`

**Interfaces:**
- Consumes: `useSiteStore().version`、`site.footer`、`site.home.tagline`、`site.runningDays`、`site.visitCount`。
- Produces: `data-test` 选择器 `footer-version`、`footer-link-about`、`footer-link-thanks`、`footer-link-help`、`footer-link-contact`、`footer-link-privacy`、`footer-link-terms`。

- [ ] **Step 1: 写失败测试**

把 `SiteFooter.spec.ts` 的 `mountFooter` 改为带 router：

```ts
const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/about', component: { template: '<div />' } },
    { path: '/thanks', component: { template: '<div />' } },
    { path: '/problems', component: { template: '<div />' } },
    { path: '/contests', component: { template: '<div />' } },
    { path: '/leaderboard', component: { template: '<div />' } },
  ],
})
await router.push('/')
await router.isReady()
return mount(SiteFooter, { global: { plugins: [pinia, router] } })
```

增加测试：

```ts
it('renders the redesigned footer with version and platform links', async () => {
  const wrapper = await mountFooter({ runningDays: 123, visitCount: 1234 })
  expect(wrapper.find('[data-test="footer-version"]').text()).toBe('V1.0')
  expect(wrapper.find('[data-test="footer-link-about"]').attributes('href')).toBe('/about')
  expect(wrapper.find('[data-test="footer-link-thanks"]').attributes('href')).toBe('/thanks')
  expect(wrapper.find('[data-test="footer-link-help"]').attributes('href')).toBe('/about#help')
  expect(wrapper.find('[data-test="footer-link-contact"]').attributes('href')).toBe('/about#contact')
  expect(wrapper.find('[data-test="footer-link-privacy"]').attributes('href')).toBe('/about#privacy')
  expect(wrapper.find('[data-test="footer-link-terms"]').attributes('href')).toBe('/about#terms')
  expect(wrapper.text()).toContain('运行中')
  expect(wrapper.text()).toContain('本站已运行 123 天')
  expect(wrapper.text()).toContain('总访问量 1,234')
})
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/layout/SiteFooter.spec.ts`

Expected: FAIL，新选择器不存在。

- [ ] **Step 3: 重写 SiteFooter 模板**

结构：

```vue
<footer class="site-footer">
  <div class="site-footer__grid">
    <section class="site-footer__brand" data-test="footer-brand">
      <AppBrand />
      <p class="site-footer__tagline">{{ site.home.tagline }}</p>
      <p v-if="site.footer.text" class="site-footer__text">{{ site.footer.text }}</p>
      <div class="site-footer__status" data-test="footer-status">
        <span class="site-footer__pulse" aria-hidden="true" />
        <span>运行中</span>
        <span>本站已运行 {{ site.runningDays }} 天</span>
        <span v-if="site.footer.showVisits">总访问量 {{ formattedVisits }}</span>
      </div>
    </section>

    <nav class="site-footer__col" aria-label="平台">
      <h2>平台</h2>
      <RouterLink data-test="footer-link-about" to="/about">关于平台</RouterLink>
      <RouterLink data-test="footer-link-thanks" to="/thanks">致谢名单</RouterLink>
      <RouterLink data-test="footer-link-help" to="/about#help">帮助文档</RouterLink>
    </nav>

    <nav class="site-footer__col" aria-label="学习">
      <h2>学习</h2>
      <RouterLink to="/problems">题库</RouterLink>
      <RouterLink to="/contests">比赛</RouterLink>
      <RouterLink to="/leaderboard">排行榜</RouterLink>
    </nav>

    <nav class="site-footer__col" aria-label="支持">
      <h2>支持</h2>
      <RouterLink data-test="footer-link-contact" to="/about#contact">联系我们</RouterLink>
      <RouterLink data-test="footer-link-privacy" to="/about#privacy">隐私政策</RouterLink>
      <RouterLink data-test="footer-link-terms" to="/about#terms">服务条款</RouterLink>
    </nav>
  </div>

  <div class="site-footer__bottom">
    <span v-if="site.footer.copyright">{{ site.footer.copyright }}</span>
    <p v-if="hasFiling" class="site-footer__filing">
      <a v-if="site.footer.icpNumber" class="site-footer__icp" href="https://beian.miit.gov.cn/" target="_blank" rel="noopener noreferrer">{{ site.footer.icpNumber }}</a>
      <span v-if="site.footer.icpNumber && site.footer.policeNumber" class="site-footer__divider" aria-hidden="true"> · </span>
      <a v-if="hasPoliceLink" class="site-footer__police" :href="site.footer.policeUrl" target="_blank" rel="noopener noreferrer">{{ site.footer.policeNumber }}</a>
      <span v-else-if="site.footer.policeNumber" class="site-footer__police-text">{{ site.footer.policeNumber }}</span>
    </p>
    <span class="site-footer__version" data-test="footer-version" :aria-label="`系统版本 ${site.version}`">{{ site.version }}</span>
  </div>
</footer>
```

保留现有 `.site-footer__filing`、`.site-footer__icp`、`.site-footer__police`、`.site-footer__divider` 类名与「ICP 与公安备案之间恰好一个 `·`」的行为，避免既有测试回归。

CSS 要求：桌面四区网格；≤960px 品牌区独占一行、链接三列；≤640px 链接两列、底部纵向；版本号使用 `--kapoj-font-mono`；链接 hover 使用品牌色；空字段不渲染分隔符；长文本 `overflow-wrap: anywhere`。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/layout/SiteFooter.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/components/layout/SiteFooter.vue apps/web/src/components/layout/SiteFooter.spec.ts
git commit -m "feat(web): redesign site footer"
```

---

### Task 7: 后台系统版本面板

**Files:**
- Create: `apps/web/src/components/admin/SiteVersionPanel.vue`
- Create: `apps/web/src/components/admin/SiteVersionPanel.spec.ts`

**Interfaces:**
- Consumes: `updateAdminSiteVersion`、`SiteAdminView`。
- Produces: 组件 props `{ version: string }`，emits `updated: [view: SiteAdminView]`；`data-test`：`version-form`、`version-input`、`version-bump-minor`、`version-bump-major`、`version-error`。

- [ ] **Step 1: 写失败测试**

按 `AdminSiteView.spec.ts` 的方式 mock `primevue/usetoast` 与 `@/api/site`，并定义完整 `siteView()` 工厂。

```ts
it('validates and saves the version', async () => {
  vi.mocked(updateAdminSiteVersion).mockResolvedValue(siteView({ version: 'V1.1' }))
  const wrapper = mount(SiteVersionPanel, {
    props: { version: 'V1.0' },
    global: { plugins: [PrimeVue] },
  })

  await wrapper.find('[data-test="version-input"]').setValue('1.0')
  await wrapper.find('form[data-test="version-form"]').trigger('submit')
  await flushPromises()
  expect(updateAdminSiteVersion).not.toHaveBeenCalled()
  expect(wrapper.find('[data-test="version-error"]').text()).toContain('V主版本.次版本')

  await wrapper.find('[data-test="version-input"]').setValue('v1.1')
  await wrapper.find('form[data-test="version-form"]').trigger('submit')
  await flushPromises()
  expect(updateAdminSiteVersion).toHaveBeenCalledWith({ version: 'V1.1' })
  expect(wrapper.emitted('updated')?.[0]?.[0]).toMatchObject({ version: 'V1.1' })
})

it('bumps minor and major versions', async () => {
  const wrapper = mount(SiteVersionPanel, { props: { version: 'V1.9' }, global: { plugins: [PrimeVue] } })
  await wrapper.find('[data-test="version-bump-minor"]').trigger('click')
  expect((wrapper.find('[data-test="version-input"]').element as HTMLInputElement).value).toBe('V1.10')
  await wrapper.find('[data-test="version-bump-major"]').trigger('click')
  expect((wrapper.find('[data-test="version-input"]').element as HTMLInputElement).value).toBe('V2.0')
})
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/admin/SiteVersionPanel.spec.ts`

Expected: FAIL，组件不存在。

- [ ] **Step 3: 实现组件**

- `versionForm` 初始为 props.version，`watch(() => props.version, v => versionForm.value = v)`。
- `normalizeInput`：trim、`v` 转 `V`、正则 `^V(\d{1,3})\.(\d{1,3})$`，去掉前导零。
- `bump(kind: 'minor' | 'major')`：解析当前输入；minor 为 `${major}.${minor+1}`，major 为 `${major+1}.0`；无效时显示错误。
- `save()`：校验后调用 `updateAdminSiteVersion({ version })`，成功 emit `updated`，toast 成功；失败 toast 错误。
- 使用 PrimeVue `InputText`、`Button`、`Message`；提示「留空或非法格式不会保存」。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/admin/SiteVersionPanel.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/components/admin/SiteVersionPanel.vue apps/web/src/components/admin/SiteVersionPanel.spec.ts
git commit -m "feat(admin): add site version panel"
```

---

### Task 8: 后台感谢页面板与二维码上传

**Files:**
- Create: `apps/web/src/components/admin/SiteThanksPanel.vue`
- Create: `apps/web/src/components/admin/SiteThanksPanel.spec.ts`

**Interfaces:**
- Consumes: `updateAdminSiteThanks`、`uploadAdminSiteThanksQR`、`deleteAdminSiteThanksQR`、`SiteThanksView`。
- Produces: props `{ thanks: SiteThanksView }`，emits `updated: [view: SiteAdminView]`；`data-test`：`thanks-form`、`thanks-message`、`thanks-donors`、`thanks-save`、`thanks-qr-file`、`thanks-qr-preview`、`thanks-qr-remove`、`thanks-error`。

- [ ] **Step 1: 写失败测试**

按 `AdminSiteView.spec.ts` 的方式 mock `primevue/usetoast`、`primevue/useconfirm` 与 `@/api/site`，并定义完整 `siteView()` 工厂。

```ts
it('parses, dedupes and saves donors', async () => {
  vi.mocked(updateAdminSiteThanks).mockResolvedValue(siteView())
  const wrapper = mount(SiteThanksPanel, {
    props: { thanks: { message: '感谢', donors: ['Alice'], qrUrl: '' } },
    global: { plugins: [PrimeVue] },
  })

  await wrapper.find('[data-test="thanks-message"]').setValue(' 感谢大家 ')
  await wrapper.find('[data-test="thanks-donors"]').setValue(' Alice \n\n Bob \nAlice ')
  await wrapper.find('form[data-test="thanks-form"]').trigger('submit')
  await flushPromises()

  expect(updateAdminSiteThanks).toHaveBeenCalledWith({
    message: '感谢大家',
    donors: ['Alice', 'Bob'],
  })
  expect(wrapper.emitted('updated')).toBeTruthy()
  expect(wrapper.text()).toContain('清空全部内容并保存，将恢复默认内容')
})

it('rejects too many donors and too-long names', async () => {
  const wrapper = mount(SiteThanksPanel, {
    props: { thanks: { message: '', donors: [], qrUrl: '' } },
    global: { plugins: [PrimeVue] },
  })
  const many = Array.from({ length: 201 }, (_, i) => `user${i}`).join('\n')
  await wrapper.find('[data-test="thanks-donors"]').setValue(many)
  await wrapper.find('form[data-test="thanks-form"]').trigger('submit')
  expect(updateAdminSiteThanks).not.toHaveBeenCalled()
  expect(wrapper.find('[data-test="thanks-error"]').text()).toContain('200')

  await wrapper.find('[data-test="thanks-donors"]').setValue('名'.repeat(31))
  await wrapper.find('form[data-test="thanks-form"]').trigger('submit')
  expect(wrapper.find('[data-test="thanks-error"]').text()).toContain('30')
})

it('uploads and removes the QR image', async () => {
  vi.mocked(uploadAdminSiteThanksQR).mockResolvedValue(
    siteView({ thanks: { message: '', donors: [], qrUrl: '/api/site/thanks-qr?v=2' } }),
  )
  const wrapper = mount(SiteThanksPanel, {
    props: { thanks: { message: '', donors: [], qrUrl: '' } },
    global: { plugins: [PrimeVue] },
  })
  const file = new File(['x'], 'qr.png', { type: 'image/png' })
  const input = wrapper.find('input[data-test="thanks-qr-file"]')
  Object.defineProperty(input.element, 'files', { configurable: true, value: [file] })
  await input.trigger('change')
  await flushPromises()
  expect(uploadAdminSiteThanksQR).toHaveBeenCalledWith(file)

  vi.mocked(deleteAdminSiteThanksQR).mockResolvedValue(siteView())
  await wrapper.find('[data-test="thanks-qr-remove"]').trigger('click')
  confirm.require.mock.calls[0][0].accept()
  await flushPromises()
  expect(deleteAdminSiteThanksQR).toHaveBeenCalled()
})
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/admin/SiteThanksPanel.spec.ts`

Expected: FAIL，组件不存在。

- [ ] **Step 3: 实现组件**

- 本地 `message`、`donorsText`，`watch` props 同步。
- `parseDonors(text)`：按 `/\r?\n/` 分割、trim、去空、按原顺序去重。
- `validate()`：message ≤ 300；donors ≤ 200；每个名字 1–30。
- `save()`：调用 `updateAdminSiteThanks`，成功 emit `updated`。
- 二维码上传：隐藏 file input，`accept="image/png,image/jpeg,image/webp,image/gif"`；校验类型和 2 MiB；调用 `uploadAdminSiteThanksQR`，成功 emit `updated`。
- 二维码移除：`confirm.require` 后调用 `deleteAdminSiteThanksQR`。
- 提示文案：「一行一个名字」「清空全部内容并保存，将恢复默认内容」。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/admin/SiteThanksPanel.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/components/admin/SiteThanksPanel.vue apps/web/src/components/admin/SiteThanksPanel.spec.ts
git commit -m "feat(admin): add thanks page panel"
```

---

### Task 9: 后台关于平台 Markdown 面板

**Files:**
- Create: `apps/web/src/components/admin/SiteAboutPanel.vue`
- Create: `apps/web/src/components/admin/SiteAboutPanel.spec.ts`

**Interfaces:**
- Consumes: `updateAdminSiteAbout`、`SiteAboutContent`、`MarkdownEditor`、`useTheme`。
- Produces: props `{ about: SiteAboutContent }`，emits `updated: [view: SiteAdminView]`；`data-test`：`about-form`、`about-editor-about`、`about-editor-contact`、`about-editor-privacy`、`about-editor-terms`、`about-editor-help`、`about-save`、`about-error`。

- [ ] **Step 1: 写失败测试**

按 `AdminSiteView.spec.ts` 的方式 mock `primevue/usetoast` 与 `@/api/site`；`MarkdownEditor` 用轻量 textarea stub，避免测试加载 md-editor-v3。

```ts
const MarkdownEditorStub = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template: `<textarea :data-test="$attrs['data-test']" :value="modelValue" @input="$emit('update:modelValue', $event.target.value)" />`,
}

it('renders five sections and saves markdown', async () => {
  vi.mocked(updateAdminSiteAbout).mockResolvedValue(siteView())
  const wrapper = mount(SiteAboutPanel, {
    props: { about: { about: '关于', contact: '联系', privacy: '隐私', terms: '条款', help: '帮助' } },
    global: { plugins: [PrimeVue], stubs: { MarkdownEditor: MarkdownEditorStub } },
  })

  expect(wrapper.find('[data-test="about-editor-about"]').exists()).toBe(true)
  expect(wrapper.find('[data-test="about-editor-help"]').exists()).toBe(true)

  await wrapper.find('[data-test="about-editor-help"]').setValue('新的帮助')
  await wrapper.find('form[data-test="about-form"]').trigger('submit')
  await flushPromises()

  expect(updateAdminSiteAbout).toHaveBeenCalledWith(expect.objectContaining({ help: '新的帮助' }))
  expect(wrapper.emitted('updated')).toBeTruthy()
  expect(wrapper.text()).toContain('清空全部内容并保存，将恢复默认内容')
})

it('rejects sections over 20000 characters', async () => {
  const wrapper = mount(SiteAboutPanel, {
    props: { about: { about: '', contact: '', privacy: '', terms: '', help: '' } },
    global: { plugins: [PrimeVue], stubs: { MarkdownEditor: MarkdownEditorStub } },
  })
  await wrapper.find('[data-test="about-editor-about"]').setValue('长'.repeat(20001))
  await wrapper.find('form[data-test="about-form"]').trigger('submit')
  expect(updateAdminSiteAbout).not.toHaveBeenCalled()
  expect(wrapper.find('[data-test="about-error"]').text()).toContain('20000')
})
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/admin/SiteAboutPanel.spec.ts`

Expected: FAIL，组件不存在。

- [ ] **Step 3: 实现组件**

- 五个字段配置：`about`/联系我们/隐私政策/服务条款/帮助文档。
- 使用原生 `<details>` 折叠，第一个默认展开；每个 `<MarkdownEditor v-model="form[key]" :theme="isDark ? 'dark' : 'light'" />`。
- `watch(() => props.about, v => form.value = { ...v }, { deep: true })`。
- 保存前校验每个字段 ≤ 20,000；失败显示 `about-error`。
- 调用 `updateAdminSiteAbout({ ...form.value })`，成功 emit `updated`。
- 提示：「内容支持 Markdown；清空全部内容并保存，将恢复默认内容」。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/admin/SiteAboutPanel.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/components/admin/SiteAboutPanel.vue apps/web/src/components/admin/SiteAboutPanel.spec.ts
git commit -m "feat(admin): add about page markdown panel"
```

---

### Task 10: 后台站点设置集成三个面板

**Files:**
- Modify: `apps/web/src/views/AdminSiteView.vue`
- Modify: `apps/web/src/views/AdminSiteView.spec.ts`

**Interfaces:**
- Consumes: Task 7/8/9 的三个面板组件。
- Produces: 页脚 Tab 顶部版本面板；新增「感谢页」「关于平台」Tab；面板 `updated` 统一调用 `applyMutation`。

- [ ] **Step 1: 写失败测试**

在 `AdminSiteView.spec.ts` 增加：

```ts
it('renders the version, thanks and about admin tabs', async () => {
  const wrapper = await mountPage()
  await openTab(wrapper, '页脚')
  expect(wrapper.find('[data-test="version-form"]').exists()).toBe(true)

  await openTab(wrapper, '感谢页')
  expect(wrapper.find('[data-test="thanks-form"]').exists()).toBe(true)

  await openTab(wrapper, '关于平台')
  expect(wrapper.find('[data-test="about-form"]').exists()).toBe(true)
  wrapper.unmount()
})
```

在 `mountPage` 的 `stubs` 增加：

```ts
MarkdownEditor: {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template: `<textarea :value="modelValue" @input="$emit('update:modelValue', $event.target.value)" />`,
},
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/AdminSiteView.spec.ts`

Expected: FAIL，新 Tab 或面板不存在。

- [ ] **Step 3: 集成面板**

在 `AdminSiteView.vue`：

- import `SiteVersionPanel`、`SiteThanksPanel`、`SiteAboutPanel`。
- TabList 增加 `<Tab value="thanks">感谢页</Tab>`、`<Tab value="about">关于平台</Tab>`，放在「页脚」之后、「部署」之前。
- 「页脚」Tab 顶部：

```vue
<SiteVersionPanel :version="view.version" @updated="applyMutation" />
```

- 新增：

```vue
<TabPanel value="thanks">
  <SiteThanksPanel :thanks="view.thanks" @updated="applyMutation" />
</TabPanel>
<TabPanel value="about">
  <SiteAboutPanel :about="view.about" @updated="applyMutation" />
</TabPanel>
```

- 给 TabList 增加横向滚动样式，避免 9 个 Tab 在窄屏溢出。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/AdminSiteView.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/views/AdminSiteView.vue apps/web/src/views/AdminSiteView.spec.ts
git commit -m "feat(admin): integrate site version thanks and about panels"
```

---

### Task 11: 感谢页代码雨组件

**Files:**
- Create: `apps/web/src/components/thanks/ThanksCodeRain.vue`
- Create: `apps/web/src/components/thanks/ThanksCodeRain.spec.ts`

**Interfaces:**
- Consumes: 无。
- Produces: props `{ names: string[] }`；`data-test`：`thanks-rain`、`thanks-canvas`、`thanks-static-list`、`thanks-donor-list`。

- [ ] **Step 1: 写失败测试**

```ts
it('renders all names in an accessible list', () => {
  const wrapper = mount(ThanksCodeRain, { props: { names: ['Alice', 'Bob'] } })
  expect(wrapper.find('[data-test="thanks-donor-list"]').text()).toContain('Alice')
  expect(wrapper.find('[data-test="thanks-donor-list"]').text()).toContain('Bob')
})

it('uses the static list when reduced motion is requested', () => {
  vi.mocked(window.matchMedia).mockReturnValue({ matches: true } as MediaQueryList)
  const wrapper = mount(ThanksCodeRain, { props: { names: ['Alice', 'Bob'] } })
  expect(wrapper.find('[data-test="thanks-static-list"]').text()).toContain('Alice')
  expect(wrapper.find('[data-test="thanks-canvas"]').exists()).toBe(false)
})

it('falls back to the static list when canvas is unavailable', () => {
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
  const wrapper = mount(ThanksCodeRain, { props: { names: ['Alice'] } })
  expect(wrapper.find('[data-test="thanks-static-list"]').exists()).toBe(true)
})

afterEach(() => {
  vi.restoreAllMocks()
})
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/components/thanks/ThanksCodeRain.spec.ts`

Expected: FAIL，组件不存在。

- [ ] **Step 3: 实现组件**

- 根元素 `<div class="thanks-rain" data-test="thanks-rain">`，包含 `<canvas data-test="thanks-canvas" aria-hidden="true" />` 和静态 `<ul data-test="thanks-static-list">`（仅在 `staticMode` 时显示）。
- 始终渲染 `<ul class="visually-hidden" data-test="thanks-donor-list">`，供读屏与测试使用。
- `onMounted`：
  - `const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false`
  - `const ctx = canvas.getContext('2d')`
  - `staticMode.value = reduce || !ctx`
  - 非静态时启动动画。
- 动画算法：
  - 列宽约 128px，列数 `max(1, floor(width / 128))`。
  - 每列维护 3–4 个名字的纵向队列，速度 24–72 px/s，颜色从 `['#35cfe0', '#7ce8f1', '#a78bfa', '#94a3b8']` 取。
  - 每帧用 `rgba(7, 11, 18, 0.18)` 覆盖形成拖尾；名字落出底部后从顶部重新进入。
  - DPR 上限 2；`ResizeObserver` 调整尺寸；`mouseenter`/`mouseleave` 暂停/继续；`visibilitychange` 隐藏时暂停。
  - `onBeforeUnmount` 取消 `requestAnimationFrame`、断开 observer、移除监听。
- 静态模式使用两列/多列 CSS 列表，保证长名单可滚动。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/components/thanks/ThanksCodeRain.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/components/thanks/ThanksCodeRain.vue apps/web/src/components/thanks/ThanksCodeRain.spec.ts
git commit -m "feat(thanks): add code rain component"
```

---

### Task 12: 感谢页 `/thanks`

**Files:**
- Create: `apps/web/src/views/ThanksView.vue`
- Create: `apps/web/src/views/ThanksView.spec.ts`

**Interfaces:**
- Consumes: `getSiteThanks`、`useSiteStore().assetUrl`、`ThanksCodeRain`。
- Produces: 页面 `data-test`：`thanks-title`、`thanks-message`、`thanks-rain`、`thanks-qr`、`thanks-qr-image`、`thanks-qr-placeholder`、`thanks-donor-count`。

- [ ] **Step 1: 写失败测试**

```ts
it('renders message, donor count and QR code', async () => {
  vi.mocked(getSiteThanks).mockResolvedValue({
    message: '感谢大家',
    donors: ['Alice', 'Bob'],
    qrUrl: '/api/site/thanks-qr?v=1',
  })
  const wrapper = await mountThanks()
  expect(wrapper.find('[data-test="thanks-title"]').text()).toContain('感谢')
  expect(wrapper.find('[data-test="thanks-message"]').text()).toContain('感谢大家')
  expect(wrapper.find('[data-test="thanks-donor-count"]').text()).toContain('2')
  expect(wrapper.find('[data-test="thanks-qr-image"]').attributes('src')).toBe('/api/site/thanks-qr?v=1')
  expect(wrapper.find('[data-test="thanks-rain"]').text()).toBe('Alice,Bob')
})

it('shows placeholders when QR and donors are empty', async () => {
  vi.mocked(getSiteThanks).mockResolvedValue({ message: '', donors: [], qrUrl: '' })
  const wrapper = await mountThanks()
  expect(wrapper.find('[data-test="thanks-qr-placeholder"]').exists()).toBe(true)
  expect(wrapper.text()).toContain('名单正在整理中')
})

it('retries after a failed load', async () => {
  vi.mocked(getSiteThanks)
    .mockRejectedValueOnce(new ApiError(500, 50000, '加载失败'))
    .mockResolvedValueOnce({ message: '', donors: [], qrUrl: '' })
  const wrapper = await mountThanks()
  expect(wrapper.text()).toContain('加载失败')
  await wrapper.find('button').trigger('click')
  await flushPromises()
  expect(getSiteThanks).toHaveBeenCalledTimes(2)
})
```

`mountThanks` 使用 Pinia + Router + `stubs: { ThanksCodeRain: { props: ['names'], template: '<div data-test="thanks-rain">{{ names.join(",") }}</div>' } }`。

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/ThanksView.spec.ts`

Expected: FAIL，页面不存在。

- [ ] **Step 3: 实现页面**

- `loading`、`error`、`data` 三个状态；`onMounted(load)`。
- 顶部 eyebrow `THANKS // 致谢名单`，标题 `感谢每一位同行者`（`data-test="thanks-title"`）。
- 左侧终端面板：标题「致谢终端」+ `ThanksCodeRain :names="data.donors"`；空名单显示「名单正在整理中」。
- 右侧二维码卡：`qrSrc = site.assetUrl(data.qrUrl)`；有图显示 `<img data-test="thanks-qr-image">`，无图显示 `data-test="thanks-qr-placeholder"`「捐赠通道准备中」。
- 显示 `共 {{ data.donors.length }} 位捐赠者`（`data-test="thanks-donor-count"`）。
- 加载中 `AppLoadingState`；失败 `AppErrorState` + `load` 重试。
- 移动端上下堆叠；终端面板高度约 360–520px。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/ThanksView.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/views/ThanksView.vue apps/web/src/views/ThanksView.spec.ts
git commit -m "feat(thanks): add public thanks page"
```

---

### Task 13: 关于平台 `/about`

**Files:**
- Create: `apps/web/src/views/AboutView.vue`
- Create: `apps/web/src/views/AboutView.spec.ts`

**Interfaces:**
- Consumes: `getSiteAbout`、`MarkdownView`、`useTheme`。
- Produces: 页面 `data-test`：`about-title`、`about-nav`、`about-section-about`、`about-section-contact`、`about-section-privacy`、`about-section-terms`、`about-section-help`、`about-empty-<key>`。

- [ ] **Step 1: 写失败测试**

```ts
it('renders five sections and anchors', async () => {
  vi.mocked(getSiteAbout).mockResolvedValue({
    about: '关于内容',
    contact: '联系内容',
    privacy: '隐私内容',
    terms: '条款内容',
    help: '帮助内容',
  })
  const wrapper = await mountAbout()
  expect(wrapper.find('[data-test="about-title"]').text()).toContain('关于平台')
  for (const key of ['about', 'contact', 'privacy', 'terms', 'help']) {
    expect(wrapper.find(`[data-test="about-section-${key}"]`).exists()).toBe(true)
  }
  expect(wrapper.find('[data-test="about-nav"]').text()).toContain('帮助文档')
  expect(wrapper.text()).toContain('关于内容')
})

it('renders placeholders for empty sections', async () => {
  vi.mocked(getSiteAbout).mockResolvedValue({
    about: '关于', contact: '', privacy: '', terms: '', help: '',
  })
  const wrapper = await mountAbout()
  expect(wrapper.find('[data-test="about-empty-contact"]').text()).toContain('暂未完善')
  expect(wrapper.find('[data-test="about-empty-help"]').text()).toContain('暂未完善')
})
```

`mountAbout` 使用 Pinia + Router + `stubs: { MarkdownView: { props: ['source'], template: '<div class="md-stub">{{ source }}</div>' } }`。

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/views/AboutView.spec.ts`

Expected: FAIL，页面不存在。

- [ ] **Step 3: 实现页面**

- `SECTIONS` 固定为：

```ts
const SECTIONS = [
  { key: 'about', label: '关于平台' },
  { key: 'contact', label: '联系我们' },
  { key: 'privacy', label: '隐私政策' },
  { key: 'terms', label: '服务条款' },
  { key: 'help', label: '帮助文档' },
] as const
```

- 左侧 sticky `nav data-test="about-nav"`，链接 `href="#key"`；移动端改为横向滚动 chips。
- 右侧每个 `<section :id="key" :data-test="\`about-section-${key}\`">`，标题 + `MarkdownView v-if="content[key]"`，否则 `<p :data-test="\`about-empty-${key}\`">该部分内容暂未完善。</p>`。
- `scroll-margin-top` 预留 header；`useTheme` 传 `:theme="isDark ? 'dark' : 'light'"`。
- 加载/失败状态复用 `AppLoadingState` / `AppErrorState`。

- [ ] **Step 4: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/views/AboutView.spec.ts`

Expected: PASS。

- [ ] **Step 5: 提交**

```bash
git add apps/web/src/views/AboutView.vue apps/web/src/views/AboutView.spec.ts
git commit -m "feat(about): add public about page"
```

---

### Task 14: 路由、E2E 与开发日志

**Files:**
- Modify: `apps/web/src/router/index.ts`
- Modify: `apps/web/src/router/index.spec.ts`
- Create: `apps/web/e2e/public-pages.spec.ts`
- Modify: `docs/开发日志.md`

**Interfaces:**
- Consumes: Task 12/13 页面组件。
- Produces: `/about`、`/thanks` 公开路由；公开页 E2E 冒烟。

- [ ] **Step 1: 写失败测试**

在 `router/index.spec.ts` 增加：

```ts
it('exposes the public about and thanks pages', () => {
  expect(router.getRoutes().find((route) => route.path === '/about')).toBeDefined()
  expect(router.getRoutes().find((route) => route.path === '/thanks')).toBeDefined()
})
```

创建 `e2e/public-pages.spec.ts`：

```ts
import { expect, test } from '@playwright/test'

test.describe('public pages', () => {
  test('footer links and about page work on mobile', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto('/')
    await expect(page.locator('[data-test="footer-version"]')).toContainText('V1.0')
    await page.locator('[data-test="footer-link-about"]').click()
    await expect(page.locator('[data-test="about-title"]')).toContainText('关于平台')
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
    expect(overflow).toBe(false)
  })

  test('thanks page renders donors or an empty state', async ({ page }) => {
    await page.goto('/thanks')
    await expect(page.locator('[data-test="thanks-title"]')).toContainText('感谢')
    await expect(page.locator('[data-test="thanks-rain"]')).toBeVisible()
  })
})
```

- [ ] **Step 2: 运行测试确认失败**

Run: `corepack pnpm --filter web test -- src/router/index.spec.ts`

Expected: FAIL，路由不存在。

- [ ] **Step 3: 注册路由**

在 `router/index.ts` 的 `DefaultLayout` children 中、`home` 之后增加：

```ts
{
  path: 'about',
  name: 'about',
  component: () => import('@/views/AboutView.vue'),
  meta: { title: '关于平台' },
},
{
  path: 'thanks',
  name: 'thanks',
  component: () => import('@/views/ThanksView.vue'),
  meta: { title: '致谢名单' },
},
```

- [ ] **Step 4: 更新开发日志**

在 `docs/开发日志.md` 末尾增加一段，记录：版本设置、感谢页、关于平台、页脚重做、迁移 `0008`、测试命令。

- [ ] **Step 5: 运行测试确认通过**

Run: `corepack pnpm --filter web test -- src/router/index.spec.ts`

Expected: PASS。

- [ ] **Step 6: 提交**

```bash
git add apps/web/src/router/index.ts apps/web/src/router/index.spec.ts \
  apps/web/e2e/public-pages.spec.ts docs/开发日志.md
git commit -m "feat(web): wire public about and thanks routes"
```

---

### Task 15: 全量验证与收尾

**Files:**
- Verify only; no planned source changes.

- [ ] **Step 1: 后端测试**

Run: `cd apps/server && go test ./internal/site ./internal/siteapi`

Expected: PASS（未设置 `KAPOJ_TEST_DATABASE_URL` 时数据库测试会 skip，记录实际输出）。

- [ ] **Step 2: 前端单元测试**

Run: `corepack pnpm --filter web test`

Expected: PASS。

- [ ] **Step 3: 类型检查与构建**

Run: `corepack pnpm --filter web build`

Expected: PASS。

- [ ] **Step 4: Lint**

Run: `corepack pnpm --filter web lint`

Expected: PASS。

- [ ] **Step 5: E2E（有运行中的测试栈时）**

Run: `corepack pnpm --filter web test:e2e -- e2e/public-pages.spec.ts`

Expected: PASS；如果本地没有测试栈，记录未运行及原因。

- [ ] **Step 6: 手工检查**

- 桌面 1440px 与移动 390px：页脚不横向溢出，四区/两列布局正常。
- 后台「页脚」Tab：版本 `+0.1` / `+1.0` 计算正确，保存后页脚立即更新。
- 后台「感谢页」：二维码上传/移除、名单去重、空内容提示正常。
- 后台「关于平台」：五个 Markdown 编辑器可保存，公开页锚点可跳转。
- 感谢页：代码雨正常；系统减少动态效果时显示静态名单；空二维码显示占位。
- 关于页：脚本标签不会执行（结合现有 sanitize 测试）。

验证通过后不需要额外提交；各任务已有独立提交。
