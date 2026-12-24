package preferences_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/preferences"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
	"github.com/kaptree/kapoj/apps/server/internal/user"
)

func newUser(t *testing.T, g *gorm.DB, name string) int64 {
	t.Helper()
	u := &user.User{
		Username:     name,
		Nickname:     name,
		Email:        name + "@example.com",
		PasswordHash: "x",
		Role:         user.RoleUser,
		Status:       user.StatusActive,
	}
	require.NoError(t, user.NewGormRepository(g).Create(context.Background(), u))
	return u.ID
}

func newService(t *testing.T) (*preferences.Service, *gorm.DB) {
	t.Helper()
	g := testutil.PG(t)
	return preferences.NewService(preferences.NewGormRepository(g)), g
}

func requireValidation(t *testing.T, err error, contains string) {
	t.Helper()
	require.Error(t, err)
	var appErr *httpx.AppError
	require.True(t, errors.As(err, &appErr), "expected AppError, got %T", err)
	assert.Equal(t, 40001, appErr.Code)
	assert.Contains(t, appErr.Message, contains)
}

func TestPreferencesDefaultsAndPersist(t *testing.T) {
	svc, g := newService(t)
	ctx := context.Background()
	uid := newUser(t, g, "pref_alice")

	initial, err := svc.Get(ctx, uid)
	require.NoError(t, err)
	assert.Equal(t, "dark", initial.Theme)
	assert.Equal(t, "cpp", initial.DefaultLanguage)
	assert.Empty(t, initial.CodeTemplates)

	saved, err := svc.Update(ctx, uid, preferences.Input{
		Theme:           "light",
		DefaultLanguage: "python3",
		CodeTemplates: map[string]string{
			"cpp":     "#include <iostream>\nint main() {}\n",
			"python3": "# custom\n",
			"c":       "",
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "light", saved.Theme)
	assert.Equal(t, "python3", saved.DefaultLanguage)
	assert.Equal(t, map[string]string{
		"cpp":     "#include <iostream>\nint main() {}\n",
		"python3": "# custom\n",
	}, saved.CodeTemplates, "empty templates are omitted")

	got, err := svc.Get(ctx, uid)
	require.NoError(t, err)
	assert.Equal(t, saved, got)
}

func TestPreferencesReplaceAndIsolateUsers(t *testing.T) {
	svc, g := newService(t)
	ctx := context.Background()
	alice := newUser(t, g, "pref_alice2")
	bob := newUser(t, g, "pref_bob")

	_, err := svc.Update(ctx, alice, preferences.Input{
		Theme:           "light",
		DefaultLanguage: "java",
		CodeTemplates:   map[string]string{"cpp": "old"},
	})
	require.NoError(t, err)

	replaced, err := svc.Update(ctx, alice, preferences.Input{
		Theme:           "dark",
		DefaultLanguage: "go",
		CodeTemplates:   map[string]string{"go": "package main\nfunc main() {}\n"},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"go": "package main\nfunc main() {}\n"}, replaced.CodeTemplates)

	bobPrefs, err := svc.Get(ctx, bob)
	require.NoError(t, err)
	assert.Equal(t, "dark", bobPrefs.Theme)
	assert.Equal(t, "cpp", bobPrefs.DefaultLanguage)
	assert.Empty(t, bobPrefs.CodeTemplates)
}

func TestPreferencesValidation(t *testing.T) {
	svc, g := newService(t)
	ctx := context.Background()
	uid := newUser(t, g, "pref_invalid")

	_, err := svc.Update(ctx, uid, preferences.Input{Theme: "sepia", DefaultLanguage: "cpp"})
	requireValidation(t, err, "主题")

	_, err = svc.Update(ctx, uid, preferences.Input{Theme: "dark", DefaultLanguage: "ruby"})
	requireValidation(t, err, "默认语言")

	_, err = svc.Update(ctx, uid, preferences.Input{
		Theme: "dark", DefaultLanguage: "cpp",
		CodeTemplates: map[string]string{"ruby": "puts 1"},
	})
	requireValidation(t, err, "模板语言")

	_, err = svc.Update(ctx, uid, preferences.Input{
		Theme: "dark", DefaultLanguage: "cpp",
		CodeTemplates: map[string]string{"cpp": strings.Repeat("a", preferences.MaxTemplateBytes+1)},
	})
	requireValidation(t, err, "16")

	tooMuch := map[string]string{}
	for _, lang := range []string{"c", "cpp", "python3", "java", "go"} {
		tooMuch[lang] = strings.Repeat("a", preferences.MaxTemplateBytes)
	}
	_, err = svc.Update(ctx, uid, preferences.Input{
		Theme: "dark", DefaultLanguage: "cpp", CodeTemplates: tooMuch,
	})
	requireValidation(t, err, "64")
}
