package site

import "time"

// Link is one editable home page card or CTA. Icon uses PrimeIcons class names
// such as "pi pi-book"; To is always an internal absolute path.
type Link struct {
	Icon        string `json:"icon"`
	IconPos     string `json:"iconPos"`
	Title       string `json:"title"`
	Description string `json:"description"`
	To          string `json:"to"`
}

// HomeContent is the structured, editable home page content stored in
// site_settings.home_json.
type HomeContent struct {
	Eyebrow          string `json:"eyebrow"`
	Title            string `json:"title"`
	TitleHighlight   string `json:"titleHighlight"`
	Tagline          string `json:"tagline"`
	Description      string `json:"description"`
	PrimaryCTA       Link   `json:"primaryCta"`
	SecondaryCTA     Link   `json:"secondaryCta"`
	QuickTitle       string `json:"quickTitle"`
	QuickLinks       []Link `json:"quickLinks"`
	GrowthTitle      string `json:"growthTitle"`
	GrowthLinks      []Link `json:"growthLinks"`
	GuestTitle       string `json:"guestTitle"`
	GuestDescription string `json:"guestDescription"`
}

// VersionInput is the admin request body for updating the site version.
type VersionInput struct {
	Version string `json:"version"`
}

// ThanksContent is the editable thanks page content stored in
// site_settings.thanks_json.
type ThanksContent struct {
	Message string   `json:"message"`
	Donors  []string `json:"donors"`
}

// ThanksView is the public read model of the thanks page. QRURL is empty when
// no donation QR image has been uploaded.
type ThanksView struct {
	Message string   `json:"message"`
	Donors  []string `json:"donors"`
	QRURL   string   `json:"qrUrl"`
}

// AboutContent is the editable about page content stored in
// site_settings.about_json. Every field is Markdown.
type AboutContent struct {
	About   string `json:"about"`
	Contact string `json:"contact"`
	Privacy string `json:"privacy"`
	Terms   string `json:"terms"`
	Help    string `json:"help"`
}

// FooterInput is the admin request body for updating the site footer.
type FooterInput struct {
	ICPNumber    string    `json:"icpNumber"`
	PoliceNumber string    `json:"policeNumber"`
	PoliceURL    string    `json:"policeUrl"`
	Copyright    string    `json:"copyright"`
	Text         string    `json:"text"`
	StartedAt    time.Time `json:"startedAt"`
	ShowVisits   bool      `json:"showVisits"`
}

// FooterView is the public read model of the footer; it never exposes the
// storage keys or the editor identity.
type FooterView struct {
	ICPNumber    string `json:"icpNumber"`
	PoliceNumber string `json:"policeNumber"`
	PoliceURL    string `json:"policeUrl"`
	Copyright    string `json:"copyright"`
	Text         string `json:"text"`
	ShowVisits   bool   `json:"showVisits"`
}

// Appearance controls the visual size of public identity elements. It is
// stored in site_settings so every page reads the same value.
type Appearance struct {
	BadgeSize int `json:"badgeSize"`
}

// CompanionSettings is the public, site-wide companion configuration. It is
// stored in site_settings.companion_json; per-user overrides live in the
// companion_states table and never rewrite these defaults.
type CompanionSettings struct {
	Enabled              bool   `json:"enabled"`
	Name                 string `json:"name"`
	DefaultActivityLevel string `json:"defaultActivityLevel"`
	ContestMute          bool   `json:"contestMute"`
	AllowUserDisable     bool   `json:"allowUserDisable"`
}

// Deployment is the admin-managed deployment metadata. It never contains cloud
// credentials, database passwords or JWT secrets.
type Deployment struct {
	SiteDomain   string `json:"siteDomain"`
	APIDomain    string `json:"apiDomain"`
	CDNDomain    string `json:"cdnDomain"`
	AssetsDomain string `json:"assetsDomain"`
	ForceHTTPS   bool   `json:"forceHttps"`
	Notes        string `json:"notes"`
}

// PublicDeployment is the public subset used for asset URL resolution. Notes
// and origin domains stay admin-only.
type PublicDeployment struct {
	CDNDomain    string `json:"cdnDomain"`
	AssetsDomain string `json:"assetsDomain"`
}

// PublicView is the public site configuration returned to visitors.
type PublicView struct {
	LogoURL     string            `json:"logoUrl"`
	FaviconURL  string            `json:"faviconUrl"`
	Version     string            `json:"version"`
	Home        HomeContent       `json:"home"`
	Footer      FooterView        `json:"footer"`
	Appearance  Appearance        `json:"appearance"`
	Companion   CompanionSettings `json:"companion"`
	Deployment  PublicDeployment  `json:"deployment"`
	StartedAt   time.Time         `json:"startedAt"`
	RunningDays int               `json:"runningDays"`
	VisitCount  int64             `json:"visitCount"`
}

// AdminView is the complete admin read model. It embeds the public view and
// adds the full deployment configuration (including notes and origin domains).
type AdminView struct {
	PublicView
	Deployment Deployment   `json:"deployment"`
	Thanks     ThanksView   `json:"thanks"`
	About      AboutContent `json:"about"`
}
