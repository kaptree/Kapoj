package preferences

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/kaptree/kapoj/apps/server/internal/dbtypes"
	"github.com/kaptree/kapoj/apps/server/internal/httpx"
)

const (
	// ThemeDark and ThemeLight are the supported theme values.
	ThemeDark  = "dark"
	ThemeLight = "light"
	// DefaultLanguage is used when a user has not chosen a programming language.
	DefaultLanguage = "cpp"
	// MaxTemplateBytes bounds one language template (UTF-8 bytes).
	MaxTemplateBytes = 16 * 1024
	// MaxTotalTemplateBytes bounds all custom templates together.
	MaxTotalTemplateBytes = 64 * 1024
)

var allowedLanguages = map[string]bool{
	"c": true, "cpp": true, "python3": true, "java": true, "go": true,
}

// Service implements preference reads and validated full updates.
type Service struct {
	repo *Repository
}

// NewService returns a Service backed by repo.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Get returns the user's preferences, falling back to defaults when no row exists.
func (s *Service) Get(ctx context.Context, userID int64) (*View, error) {
	pref, err := s.repo.GetByUserID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		v := defaultView()
		return &v, nil
	}
	if err != nil {
		return nil, err
	}
	return viewFromModel(pref), nil
}

// Update validates and replaces the user's preferences.
func (s *Service) Update(ctx context.Context, userID int64, in Input) (*View, error) {
	theme, lang, templates, err := validateInput(in)
	if err != nil {
		return nil, err
	}
	pref := &Preference{
		UserID:          userID,
		Theme:           theme,
		DefaultLanguage: lang,
		CodeTemplates:   dbtypes.JSON[map[string]string]{Data: templates},
	}
	saved, err := s.repo.Upsert(ctx, pref)
	if err != nil {
		return nil, err
	}
	return viewFromModel(saved), nil
}

func validateInput(in Input) (string, string, map[string]string, error) {
	theme := in.Theme
	if theme != ThemeDark && theme != ThemeLight {
		return "", "", nil, httpx.ErrValidation("主题必须是 dark 或 light")
	}
	if !allowedLanguages[in.DefaultLanguage] {
		return "", "", nil, httpx.ErrValidation("默认语言不受支持")
	}
	templates := make(map[string]string, len(in.CodeTemplates))
	total := 0
	for lang, code := range in.CodeTemplates {
		if !allowedLanguages[lang] {
			return "", "", nil, httpx.ErrValidation("不支持的模板语言：" + lang)
		}
		if code == "" {
			continue
		}
		if len(code) > MaxTemplateBytes {
			return "", "", nil, httpx.ErrValidation("单个语言代码模板不能超过 16 KiB")
		}
		total += len(code)
		if total > MaxTotalTemplateBytes {
			return "", "", nil, httpx.ErrValidation("代码模板总大小不能超过 64 KiB")
		}
		templates[lang] = code
	}
	return theme, in.DefaultLanguage, templates, nil
}
