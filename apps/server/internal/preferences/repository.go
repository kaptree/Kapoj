package preferences

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository persists account preferences.
type Repository struct {
	db *gorm.DB
}

// NewGormRepository returns a GORM-backed repository.
func NewGormRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// GetByUserID returns the stored row, or gorm.ErrRecordNotFound when absent.
func (r *Repository) GetByUserID(ctx context.Context, userID int64) (*Preference, error) {
	var pref Preference
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&pref).Error; err != nil {
		return nil, err
	}
	return &pref, nil
}

// Upsert creates or replaces the user's preference row.
func (r *Repository) Upsert(ctx context.Context, pref *Preference) (*Preference, error) {
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"theme", "default_language", "code_templates", "updated_at"}),
	}).Create(pref).Error
	if err != nil {
		return nil, err
	}
	return r.GetByUserID(ctx, pref.UserID)
}
