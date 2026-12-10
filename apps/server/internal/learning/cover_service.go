package learning

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
)

const (
	defaultMaxCoverBytes = 2 << 20
	coverDir             = "learning-paths/covers"
)

// CoverLimitProvider supplies the admin-configured learning path cover limit.
type CoverLimitProvider interface {
	LearningPathCoverMaxBytes(ctx context.Context) (int64, error)
}

// ErrCoverNotFound means the path has no uploaded cover, or the stored object
// is missing.
var ErrCoverNotFound = errors.New("learning: cover not found")

// CoverImage is an uploaded learning path cover ready to be served.
type CoverImage struct {
	ContentType string
	Data        []byte
}

// UploadCover validates and stores a learning path cover, replacing any
// previous upload. External cover_url is left untouched.
func (s *Service) UploadCover(ctx context.Context, v Viewer, pathID int64, r io.Reader) (*PathItem, error) {
	path, err := s.writablePath(ctx, v, pathID)
	if err != nil {
		return nil, err
	}
	if s.store == nil {
		return nil, httpx.ErrValidation("封面存储未配置")
	}
	maxBytes := s.coverMaxBytes(ctx)

	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, httpx.ErrValidation("请选择要上传的封面图片")
	}
	if int64(len(data)) > maxBytes {
		return nil, httpx.ErrValidation("封面不能超过 " + coverLimitLabel(maxBytes))
	}
	contentType := http.DetectContentType(data)
	if !allowedCoverType(contentType) {
		return nil, httpx.ErrValidation("封面仅支持 PNG、JPEG、WebP 或 GIF 图片")
	}

	key := fmt.Sprintf("%s/%s", coverDir, randomCoverHex(16))
	if _, err := s.store.Put(ctx, key, bytes.NewReader(data), maxBytes); err != nil {
		if errors.Is(err, storage.ErrTooLarge) {
			return nil, httpx.ErrValidation("封面不能超过 " + coverLimitLabel(maxBytes))
		}
		return nil, err
	}

	oldKey := path.CoverKey
	path.CoverKey = key
	path.CoverContentType = contentType
	if err := s.repo.Update(ctx, path); err != nil {
		_ = s.store.Delete(ctx, key)
		return nil, err
	}
	if oldKey != "" && oldKey != key {
		_ = s.store.Delete(ctx, oldKey)
	}
	return s.item(ctx, v, pathID)
}

// DeleteCover clears the uploaded cover reference and removes the stored file.
// It is idempotent; the external cover_url is not touched.
func (s *Service) DeleteCover(ctx context.Context, v Viewer, pathID int64) (*PathItem, error) {
	path, err := s.writablePath(ctx, v, pathID)
	if err != nil {
		return nil, err
	}
	oldKey := path.CoverKey
	if oldKey == "" {
		return s.item(ctx, v, pathID)
	}
	path.CoverKey = ""
	path.CoverContentType = ""
	if err := s.repo.Update(ctx, path); err != nil {
		return nil, err
	}
	if s.store != nil {
		_ = s.store.Delete(ctx, oldKey)
	}
	return s.item(ctx, v, pathID)
}

// Cover returns the uploaded cover bytes for a path. The cover is public.
func (s *Service) Cover(ctx context.Context, pathID int64) (*CoverImage, error) {
	path, err := s.repo.FindByID(ctx, pathID)
	if err != nil {
		return nil, mapServiceError(err)
	}
	if path.CoverKey == "" || s.store == nil {
		return nil, ErrCoverNotFound
	}
	f, err := s.store.Open(ctx, path.CoverKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrCoverNotFound
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	maxBytes := s.coverMaxBytes(ctx)
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrCoverNotFound
	}
	return &CoverImage{ContentType: path.CoverContentType, Data: data}, nil
}

func (s *Service) coverMaxBytes(ctx context.Context) int64 {
	if s.coverLimit == nil {
		return defaultMaxCoverBytes
	}
	if limit, err := s.coverLimit.LearningPathCoverMaxBytes(ctx); err == nil && limit > 0 {
		return limit
	}
	return defaultMaxCoverBytes
}

func coverLimitLabel(limit int64) string {
	if limit%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", limit>>20)
	}
	return fmt.Sprintf("%.1f MiB", float64(limit)/(1<<20))
}

func allowedCoverType(contentType string) bool {
	switch contentType {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return true
	}
	return false
}

func randomCoverHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
