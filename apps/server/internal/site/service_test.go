package site_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/site"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
)

func newSite(t *testing.T) (*site.Service, site.Repository, storage.Storage) {
	t.Helper()
	g := testutil.PG(t)
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	repo := site.NewGormRepository(g)
	return site.NewService(repo, store, site.DefaultSiteVersion), repo, store
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func assertCode(t *testing.T, err error, code int) {
	t.Helper()
	var appErr *httpx.AppError
	if assert.True(t, errors.As(err, &appErr), "want AppError %d, got %v", code, err) {
		assert.Equal(t, code, appErr.Code)
	}
}

func TestSiteSettingsLazyDefaults(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()
	view, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, "KAPOJ // ONLINE JUDGE", view.Home.Eyebrow)
	assert.Equal(t, "欢迎来到", view.Home.Title)
	assert.Equal(t, "kapOJ", view.Home.TitleHighlight)
	assert.Len(t, view.Home.QuickLinks, 4)
	assert.True(t, view.Footer.ShowVisits)
	assert.Equal(t, int64(0), view.VisitCount)
	assert.NotZero(t, view.StartedAt)

	again, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, view.StartedAt, again.StartedAt)
}

func TestSiteAppearanceSettings(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()

	view, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, 22, view.Appearance.BadgeSize)

	updated, err := svc.UpdateAppearance(ctx, 1, site.Appearance{BadgeSize: 40, CoverMaxBytes: 2 << 20})
	require.NoError(t, err)
	assert.Equal(t, 40, updated.Appearance.BadgeSize)

	_, err = svc.UpdateAppearance(ctx, 1, site.Appearance{BadgeSize: 15, CoverMaxBytes: 2 << 20})
	assertCode(t, err, 40001)
	_, err = svc.UpdateAppearance(ctx, 1, site.Appearance{BadgeSize: 49, CoverMaxBytes: 2 << 20})
	assertCode(t, err, 40001)
}

func TestDeploymentSettingsValidationAndPublicSubset(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()

	public, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Empty(t, public.Deployment.CDNDomain)
	admin, err := svc.Admin(ctx)
	require.NoError(t, err)
	assert.Empty(t, admin.Deployment.SiteDomain)

	view, err := svc.UpdateDeployment(ctx, 1, site.Deployment{
		SiteDomain:   "https://oj.example.com/",
		APIDomain:    "https://api.example.com",
		CDNDomain:    "https://cdn.example.com/",
		AssetsDomain: "https://assets.example.com",
		ForceHTTPS:   true,
		Notes:        "主站与 CDN 使用不同证书。",
	})
	require.NoError(t, err)
	assert.Equal(t, "https://oj.example.com", view.Deployment.SiteDomain)
	assert.Equal(t, "https://cdn.example.com", view.Deployment.CDNDomain)

	public, err = svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, "https://cdn.example.com", public.Deployment.CDNDomain)
	assert.Equal(t, "https://assets.example.com", public.Deployment.AssetsDomain)

	again, err := svc.Admin(ctx)
	require.NoError(t, err)
	assert.Equal(t, "主站与 CDN 使用不同证书。", again.Deployment.Notes)
	assert.True(t, again.Deployment.ForceHTTPS)

	for _, in := range []site.Deployment{
		{SiteDomain: ""},
		{SiteDomain: "oj.example.com"},
		{SiteDomain: "ftp://oj.example.com"},
		{SiteDomain: "https://oj.example.com/path"},
		{SiteDomain: "https://oj.example.com?x=1"},
		{SiteDomain: "https://oj.example.com#top"},
		{SiteDomain: "https://user:pass@oj.example.com"},
		{SiteDomain: "https://oj.example.com", Notes: strings.Repeat("注", 501)},
	} {
		_, err := svc.UpdateDeployment(ctx, 1, in)
		assertCode(t, err, 40001)
	}
}

func TestSiteHomeValidation(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()
	bad := site.DefaultHomeContent()
	bad.PrimaryCTA.To = "javascript:alert(1)"
	_, err := svc.UpdateHome(ctx, 1, bad)
	assertCode(t, err, 40001)

	bad = site.DefaultHomeContent()
	bad.QuickLinks = append(bad.QuickLinks, bad.QuickLinks[0])
	_, err = svc.UpdateHome(ctx, 1, bad)
	assertCode(t, err, 40001)
}

func TestDefaultHomeLinksHaveIconPos(t *testing.T) {
	home := site.DefaultHomeContent()
	links := append([]site.Link{}, home.QuickLinks...)
	links = append(links, home.GrowthLinks...)
	links = append(links, home.PrimaryCTA, home.SecondaryCTA)
	require.NotEmpty(t, links)
	for _, link := range links {
		assert.Contains(t, []string{"left", "right"}, link.IconPos, "link %q", link.Title)
	}
}

func TestSiteHomeTaglineValidationAndTrim(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()

	bad := site.DefaultHomeContent()
	bad.Tagline = strings.Repeat("长", 81)
	_, err := svc.UpdateHome(ctx, 1, bad)
	assertCode(t, err, 40001)

	home := site.DefaultHomeContent()
	home.Tagline = "  新的品牌宣传语  "
	view, err := svc.UpdateHome(ctx, 1, home)
	require.NoError(t, err)
	assert.Equal(t, "新的品牌宣传语", view.Home.Tagline)
}

func TestSiteHomeNormalizesEmptyIconPos(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()
	home := site.DefaultHomeContent()
	home.QuickLinks[0].IconPos = ""
	home.GrowthLinks[0].IconPos = ""

	view, err := svc.UpdateHome(ctx, 1, home)
	require.NoError(t, err)
	assert.Equal(t, "left", view.Home.QuickLinks[0].IconPos)
	assert.Equal(t, "left", view.Home.GrowthLinks[0].IconPos)

	pub, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, "left", pub.Home.QuickLinks[0].IconPos)
	assert.Equal(t, "left", pub.Home.GrowthLinks[0].IconPos)
}

func TestSiteFooterValidation(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()
	in := site.DefaultFooterInput()
	in.PoliceURL = "http://example.com"
	_, err := svc.UpdateFooter(ctx, 1, in)
	assertCode(t, err, 40001)

	in = site.DefaultFooterInput()
	in.StartedAt = time.Now().Add(48 * time.Hour)
	_, err = svc.UpdateFooter(ctx, 1, in)
	assertCode(t, err, 40001)

	in = site.DefaultFooterInput()
	in.StartedAt = time.Now().Add(-72 * time.Hour)
	view, err := svc.UpdateFooter(ctx, 1, in)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, view.RunningDays, 2)
}

func TestSiteCompanionDefaults(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()

	want := site.CompanionSettings{
		Enabled:              true,
		Name:                 "Koj",
		DefaultActivityLevel: "normal",
		ContestMute:          true,
		AllowUserDisable:     true,
	}
	public, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, public.Companion)

	admin, err := svc.Admin(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, admin.Companion)
}

func TestSiteCompanionFallsBackForEmptyJSON(t *testing.T) {
	g := testutil.PG(t)
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	svc := site.NewService(site.NewGormRepository(g), store, site.DefaultSiteVersion)
	ctx := context.Background()

	require.NoError(t, g.Exec(`
		INSERT INTO site_settings (id, started_at, updated_at, companion_json)
		VALUES (1, now(), now(), '{}'::jsonb)`).Error)

	admin, err := svc.Admin(ctx)
	require.NoError(t, err)
	assert.Equal(t, site.DefaultCompanionSettings(), admin.Companion)
}

func TestSiteCompanionUpdateAndValidation(t *testing.T) {
	svc, repo, _ := newSite(t)
	ctx := context.Background()

	in := site.CompanionSettings{
		Enabled:              false,
		Name:                 "  小助手  ",
		DefaultActivityLevel: "lively",
		ContestMute:          false,
		AllowUserDisable:     false,
	}
	view, err := svc.UpdateCompanion(ctx, 7, in)
	require.NoError(t, err)
	assert.Equal(t, site.CompanionSettings{
		Enabled:              false,
		Name:                 "小助手",
		DefaultActivityLevel: "lively",
		ContestMute:          false,
		AllowUserDisable:     false,
	}, view.Companion)

	stored, err := repo.Get(ctx)
	require.NoError(t, err)
	assert.Equal(t, "小助手", stored.Companion.Data.Name)
	assert.Equal(t, "lively", stored.Companion.Data.DefaultActivityLevel)
	assert.False(t, stored.Companion.Data.Enabled)
	assert.Equal(t, int64(7), stored.UpdatedBy)

	public, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, view.Companion, public.Companion)

	for _, bad := range []site.CompanionSettings{
		{Name: "", DefaultActivityLevel: "normal"},
		{Name: "   ", DefaultActivityLevel: "normal"},
		{Name: strings.Repeat("名", 21), DefaultActivityLevel: "normal"},
		{Name: "Koj", DefaultActivityLevel: "chaotic"},
		{Name: "Koj", DefaultActivityLevel: ""},
	} {
		_, err := svc.UpdateCompanion(ctx, 1, bad)
		assertCode(t, err, 40001)
	}
}

func TestSiteVisitCounter(t *testing.T) {
	svc, _, _ := newSite(t)
	ctx := context.Background()
	n, err := svc.RecordVisit(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	n, err = svc.RecordVisit(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(2), n)
}

func TestSiteLogoLifecycle(t *testing.T) {
	svc, repo, store := newSite(t)
	ctx := context.Background()
	png := pngBytes(t)
	view, err := svc.UploadLogo(ctx, 1, bytes.NewReader(png))
	require.NoError(t, err)
	assert.Contains(t, view.LogoURL, "/api/site/logo?v=")
	oldURL := view.LogoURL
	settings, err := repo.Get(ctx)
	require.NoError(t, err)
	oldKey := settings.LogoKey

	img, err := svc.Logo(ctx)
	require.NoError(t, err)
	assert.Equal(t, "image/png", img.ContentType)
	assert.Equal(t, png, img.Data)

	view, err = svc.UploadLogo(ctx, 1, bytes.NewReader(png))
	require.NoError(t, err)
	assert.NotEqual(t, oldURL, view.LogoURL)
	_, err = store.Open(ctx, oldKey)
	assert.ErrorIs(t, err, storage.ErrNotFound, "old logo file must be cleaned")

	view, err = svc.DeleteLogo(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, view.LogoURL)
	_, err = svc.Logo(ctx)
	assert.ErrorIs(t, err, site.ErrNotFound)
}

func TestSiteRejectsNonImage(t *testing.T) {
	svc, _, _ := newSite(t)
	_, err := svc.UploadFavicon(context.Background(), 1, bytes.NewBufferString("<svg/>"))
	assertCode(t, err, 40001)
}

func TestSiteVersionComesFromConfig(t *testing.T) {
	g := testutil.PG(t)
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	svc := site.NewService(site.NewGormRepository(g), store, "V2.7")
	ctx := context.Background()

	public, err := svc.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, "V2.7", public.Version)

	// An empty configured version falls back to the historical default.
	fallback := site.NewService(site.NewGormRepository(g), store, "")
	public, err = fallback.Public(ctx)
	require.NoError(t, err)
	assert.Equal(t, site.DefaultSiteVersion, public.Version)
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
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("user%d", i)
	}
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
