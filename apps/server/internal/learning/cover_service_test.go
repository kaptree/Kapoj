package learning_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/learning"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
)

func coverPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestLearningPathCoverLifecycle(t *testing.T) {
	e := newPathEnv(t)
	ctx := context.Background()
	authorView := viewerFor(e.author)
	path := e.createPath(t, authorView, learning.PathInput{
		Title: "封面路线", CoverURL: "https://example.com/cover.png",
	})

	png := coverPNG(t)
	item, err := e.svc.UploadCover(ctx, authorView, path.ID, bytes.NewReader(png))
	require.NoError(t, err)
	assert.True(t, item.CoverUploaded)
	assert.Contains(t, item.CoverImageURL, "/api/learning-paths/")
	assert.Contains(t, item.CoverImageURL, "/cover?v=")

	image, err := e.svc.Cover(ctx, path.ID)
	require.NoError(t, err)
	assert.Equal(t, "image/png", image.ContentType)
	assert.Equal(t, png, image.Data)

	var stored learning.LearningPath
	require.NoError(t, e.db.First(&stored, path.ID).Error)
	oldKey := stored.CoverKey
	require.NotEmpty(t, oldKey)

	item, err = e.svc.UploadCover(ctx, authorView, path.ID, bytes.NewReader(png))
	require.NoError(t, err)
	require.NotEmpty(t, item.CoverImageURL)
	_, err = e.store.Open(ctx, oldKey)
	assert.ErrorIs(t, err, storage.ErrNotFound, "replaced cover must be cleaned")

	item, err = e.svc.DeleteCover(ctx, authorView, path.ID)
	require.NoError(t, err)
	assert.False(t, item.CoverUploaded)
	assert.Equal(t, "https://example.com/cover.png", item.CoverImageURL,
		"deleting an upload falls back to the external URL")
	_, err = e.svc.Cover(ctx, path.ID)
	assert.ErrorIs(t, err, learning.ErrCoverNotFound)
}

func TestLearningPathCoverRejectsInvalidUpload(t *testing.T) {
	e := newPathEnv(t)
	ctx := context.Background()
	authorView := viewerFor(e.author)
	path := e.createPath(t, authorView, learning.PathInput{Title: "封面校验"})

	_, err := e.svc.UploadCover(ctx, authorView, path.ID, bytes.NewBufferString("<svg/>"))
	requireAppError(t, err, 400, 40001)
	_, err = e.svc.UploadCover(ctx, authorView, path.ID, bytes.NewReader(nil))
	requireAppError(t, err, 400, 40001)
}
