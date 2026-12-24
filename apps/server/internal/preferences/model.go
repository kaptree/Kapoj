package preferences

import (
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
)

// Preference stores a user's account-synced UI and code preferences.
type Preference struct {
	UserID          int64                           `gorm:"primaryKey"`
	Theme           string                          `gorm:"size:10;not null;default:'dark'"`
	DefaultLanguage string                          `gorm:"size:20;not null;default:'cpp'"`
	CodeTemplates   dbtypes.JSON[map[string]string] `gorm:"column:code_templates;type:jsonb;not null;default:'{}'"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TableName returns the database table name.
func (Preference) TableName() string { return "user_preferences" }
