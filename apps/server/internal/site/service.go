package site

import (
	"context"
	"fmt"
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
)

const (
	defaultBadgeSize     = 22
	minBadgeSize         = 16
	maxBadgeSize         = 48
	defaultCoverMaxBytes = 2 << 20
	minCoverMaxBytes     = 1 << 20
	maxCoverMaxBytes     = 20 << 20
)

// Service implements site configuration reads and writes.
type Service struct {
	repo    Repository
	store   storage.Storage
	version string
	now     func() time.Time
}

// NewService constructs a site service backed by repo and store. version comes
// from the release configuration (KAPOJ_SITE_VERSION); an empty value falls
// back to the historical default.
func NewService(repo Repository, store storage.Storage, version string) *Service {
	if version == "" {
		version = DefaultSiteVersion
	}
	return &Service{repo: repo, store: store, version: version, now: time.Now}
}

// Public returns the public site configuration.
func (s *Service) Public(ctx context.Context) (*PublicView, error) {
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	count, err := s.repo.VisitCount(ctx)
	if err != nil {
		return nil, err
	}
	return s.view(settings, count), nil
}

// Admin returns the complete admin view: the public view plus full deployment
// settings. The public subset (CDN/assets domains) is still present in
// PublicView.Deployment but is shadowed by the full field in JSON.
func (s *Service) Admin(ctx context.Context) (*AdminView, error) {
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	count, err := s.repo.VisitCount(ctx)
	if err != nil {
		return nil, err
	}
	about := settings.About.Data
	if isZeroAbout(about) {
		about = DefaultAboutContent()
	}
	return &AdminView{
		PublicView: *s.view(settings, count),
		Deployment: settings.Deployment.Data,
		Thanks:     *s.thanksView(settings),
		About:      about,
	}, nil
}

// UpdateHome validates and stores the whole home page content.
func (s *Service) UpdateHome(ctx context.Context, actorID int64, in HomeContent) (*AdminView, error) {
	if err := validateHome(&in); err != nil {
		return nil, err
	}
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	settings.Home = dbtypes.JSON[HomeContent]{Data: in}
	settings.UpdatedBy = actorID
	if err := s.repo.Update(ctx, settings); err != nil {
		return nil, err
	}
	return s.Admin(ctx)
}

// UpdateFooter validates and stores the footer fields and running start date.
func (s *Service) UpdateFooter(ctx context.Context, actorID int64, in FooterInput) (*AdminView, error) {
	if err := validateFooter(&in); err != nil {
		return nil, err
	}
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	settings.FooterICP = in.ICPNumber
	settings.FooterPolice = in.PoliceNumber
	settings.FooterPoliceURL = in.PoliceURL
	settings.FooterCopyright = in.Copyright
	settings.FooterText = in.Text
	settings.StartedAt = in.StartedAt
	settings.ShowVisits = in.ShowVisits
	settings.UpdatedBy = actorID
	if err := s.repo.Update(ctx, settings); err != nil {
		return nil, err
	}
	return s.Admin(ctx)
}

// UpdateAppearance validates and stores visual settings shared by public
// identity components.
func (s *Service) UpdateAppearance(ctx context.Context, actorID int64, in Appearance) (*AdminView, error) {
	if in.BadgeSize < minBadgeSize || in.BadgeSize > maxBadgeSize {
		return nil, httpx.ErrValidation(fmt.Sprintf("徽章大小需为 %d–%d px", minBadgeSize, maxBadgeSize))
	}
	if in.CoverMaxBytes < minCoverMaxBytes || in.CoverMaxBytes > maxCoverMaxBytes {
		return nil, httpx.ErrValidation("学习路线封面大小需为 1–20 MiB")
	}
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	settings.BadgeSize = in.BadgeSize
	settings.CoverMaxBytes = in.CoverMaxBytes
	settings.UpdatedBy = actorID
	if err := s.repo.Update(ctx, settings); err != nil {
		return nil, err
	}
	return s.Admin(ctx)
}

// UpdateCompanion validates and stores the site-wide companion defaults.
func (s *Service) UpdateCompanion(ctx context.Context, actorID int64, in CompanionSettings) (*AdminView, error) {
	if err := validateCompanion(&in); err != nil {
		return nil, err
	}
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	settings.Companion = dbtypes.JSON[CompanionSettings]{Data: in}
	settings.UpdatedBy = actorID
	if err := s.repo.Update(ctx, settings); err != nil {
		return nil, err
	}
	return s.Admin(ctx)
}

// UpdateDeployment validates and stores the deployment metadata.
func (s *Service) UpdateDeployment(ctx context.Context, actorID int64, in Deployment) (*AdminView, error) {
	if err := validateDeployment(&in); err != nil {
		return nil, err
	}
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	settings.Deployment = dbtypes.JSON[Deployment]{Data: in}
	settings.UpdatedBy = actorID
	if err := s.repo.Update(ctx, settings); err != nil {
		return nil, err
	}
	return s.Admin(ctx)
}

// UpdateThanks validates and stores the thanks page content.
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

// UpdateAbout validates and stores the about page Markdown sections.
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

// PublicThanks returns the public thanks page content and QR URL.
func (s *Service) PublicThanks(ctx context.Context) (*ThanksView, error) {
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}
	return s.thanksView(settings), nil
}

// PublicAbout returns the public about page content.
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

// LearningPathCoverMaxBytes exposes the admin-configured upload limit to the
// learning path cover service.
func (s *Service) LearningPathCoverMaxBytes(ctx context.Context) (int64, error) {
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return 0, err
	}
	if settings.CoverMaxBytes < minCoverMaxBytes || settings.CoverMaxBytes > maxCoverMaxBytes {
		return defaultCoverMaxBytes, nil
	}
	return settings.CoverMaxBytes, nil
}

// RecordVisit atomically increments the total visit counter and returns the new
// value. showVisits only controls footer display, never counting.
func (s *Service) RecordVisit(ctx context.Context) (int64, error) {
	return s.repo.IncrementVisit(ctx)
}

// RecordVisitByIP increments the total visit counter and records the client IP
// once for the current server-local calendar day for the admin activity chart.
func (s *Service) RecordVisitByIP(ctx context.Context, ip string) (int64, error) {
	count, err := s.repo.IncrementVisit(ctx)
	if err != nil {
		return 0, err
	}
	visitDate := s.now().In(time.Local).Format("2006-01-02")
	if err := s.repo.RecordDailyVisitIP(ctx, visitDate, ip); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Service) view(settings *Settings, visitCount int64) *PublicView {
	now := s.now().UTC()
	startedAt := settings.StartedAt.UTC()
	runningDays := 0
	if !startedAt.IsZero() {
		runningDays = int(now.Sub(startedAt) / (24 * time.Hour))
		if runningDays < 0 {
			runningDays = 0
		}
	}

	home := settings.Home.Data
	if isZeroHome(home) {
		home = DefaultHomeContent()
	}

	badgeSize := settings.BadgeSize
	if badgeSize < minBadgeSize || badgeSize > maxBadgeSize {
		badgeSize = defaultBadgeSize
	}
	coverMaxBytes := settings.CoverMaxBytes
	if coverMaxBytes < minCoverMaxBytes || coverMaxBytes > maxCoverMaxBytes {
		coverMaxBytes = defaultCoverMaxBytes
	}

	view := &PublicView{
		Version: s.version,
		Home:    home,
		Footer: FooterView{
			ICPNumber:    settings.FooterICP,
			PoliceNumber: settings.FooterPolice,
			PoliceURL:    settings.FooterPoliceURL,
			Copyright:    settings.FooterCopyright,
			Text:         settings.FooterText,
			ShowVisits:   settings.ShowVisits,
		},
		Appearance: Appearance{BadgeSize: badgeSize, CoverMaxBytes: coverMaxBytes},
		Companion:  normalizeCompanion(settings.Companion.Data),
		Deployment: PublicDeployment{
			CDNDomain:    settings.Deployment.Data.CDNDomain,
			AssetsDomain: settings.Deployment.Data.AssetsDomain,
		},
		StartedAt:   startedAt,
		RunningDays: runningDays,
		VisitCount:  visitCount,
	}
	// The timestamp version lets a replaced image bypass long-lived caches.
	if settings.LogoKey != "" {
		view.LogoURL = fmt.Sprintf("/api/site/logo?v=%d", settings.UpdatedAt.UnixNano())
	}
	if settings.FaviconKey != "" {
		view.FaviconURL = fmt.Sprintf("/api/site/favicon?v=%d", settings.UpdatedAt.UnixNano())
	}
	return view
}

func isZeroHome(home HomeContent) bool {
	return home.Eyebrow == "" &&
		home.Title == "" &&
		home.TitleHighlight == "" &&
		home.Tagline == "" &&
		home.Description == "" &&
		home.PrimaryCTA == (Link{}) &&
		home.SecondaryCTA == (Link{}) &&
		home.QuickTitle == "" &&
		len(home.QuickLinks) == 0 &&
		home.GrowthTitle == "" &&
		len(home.GrowthLinks) == 0 &&
		home.GuestTitle == "" &&
		home.GuestDescription == ""
}
