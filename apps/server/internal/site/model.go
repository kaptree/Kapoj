package site

import (
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
)

// settingsID is the fixed primary key of the singleton site_settings row.
const settingsID int16 = 1

// Settings is the singleton site configuration row. Branding and footer fields
// are plain columns; the editable home page is stored as a JSONB document so
// its structure can evolve without adding dozens of columns.
type Settings struct {
	ID                  int16                           `gorm:"primaryKey"`
	LogoKey             string                          `gorm:"column:logo_key;size:255;not null;default:''"`
	LogoContentType     string                          `gorm:"column:logo_content_type;size:100;not null;default:''"`
	FaviconKey          string                          `gorm:"column:favicon_key;size:255;not null;default:''"`
	FaviconContentType  string                          `gorm:"column:favicon_content_type;size:100;not null;default:''"`
	StartedAt           time.Time                       `gorm:"column:started_at;type:timestamptz;not null"`
	FooterICP           string                          `gorm:"column:footer_icp;size:100;not null;default:''"`
	FooterPolice        string                          `gorm:"column:footer_police;size:100;not null;default:''"`
	FooterPoliceURL     string                          `gorm:"column:footer_police_url;size:500;not null;default:''"`
	FooterCopyright     string                          `gorm:"column:footer_copyright;size:200;not null;default:''"`
	FooterText          string                          `gorm:"column:footer_text;type:text;not null;default:''"`
	ShowVisits          bool                            `gorm:"column:show_visits;not null;default:true"`
	BadgeSize           int                             `gorm:"column:badge_size;not null;default:22"`
	CoverMaxBytes       int64                           `gorm:"column:cover_max_bytes;not null;default:2097152"`
	SiteVersion         string                          `gorm:"column:site_version;size:20;not null;default:'V1.0'"`
	ThanksQRKey         string                          `gorm:"column:thanks_qr_key;size:255;not null;default:''"`
	ThanksQRContentType string                          `gorm:"column:thanks_qr_content_type;size:100;not null;default:''"`
	Home                dbtypes.JSON[HomeContent]       `gorm:"column:home_json;type:jsonb;not null;default:'{}'"`
	Companion           dbtypes.JSON[CompanionSettings] `gorm:"column:companion_json;type:jsonb;not null;default:'{}'"`
	Deployment          dbtypes.JSON[Deployment]        `gorm:"column:deployment_json;type:jsonb;not null;default:'{}'"`
	Thanks              dbtypes.JSON[ThanksContent]     `gorm:"column:thanks_json;type:jsonb;not null;default:'{}'"`
	About               dbtypes.JSON[AboutContent]      `gorm:"column:about_json;type:jsonb;not null;default:'{}'"`
	UpdatedBy           int64                           `gorm:"column:updated_by;not null;default:0"`
	UpdatedAt           time.Time                       `gorm:"type:timestamptz;not null"`
}

// TableName keeps the singleton table name from the design document.
func (Settings) TableName() string { return "site_settings" }

// VisitCounter is the singleton total-visit counter row.
type VisitCounter struct {
	ID        int16     `gorm:"primaryKey"`
	Count     int64     `gorm:"not null;default:0"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null"`
}

// TableName keeps the singleton table name from the design document.
func (VisitCounter) TableName() string { return "site_visit_counters" }

// DailyVisitIP records one unique visitor IP per local calendar day so the
// admin dashboard can chart daily visited-IP counts without storing event rows.
type DailyVisitIP struct {
	VisitDate  time.Time `gorm:"column:visit_date;type:date;primaryKey"`
	IP         string    `gorm:"column:ip;size:45;primaryKey"`
	VisitCount int64     `gorm:"column:visit_count;not null;default:1"`
	CreatedAt  time.Time `gorm:"type:timestamptz;not null"`
}

// TableName fixes the migration table name.
func (DailyVisitIP) TableName() string { return "site_daily_visit_ips" }
