package asset

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound     = errors.New("asset not found")
	ErrFileTooLarge = errors.New("file exceeds maximum allowed size")
)

const MaxAssetBytes = 50 * 1024 * 1024 // 50 MiB limit for local uploads & downloads

// Asset represents a locally persisted media file.
type Asset struct {
	ID          string `json:"id"`
	SHA256      string `json:"sha256"`
	MimeType    string `json:"mimeType"`
	FileName    string `json:"fileName"`
	StoragePath string `json:"-"`
	SizeBytes   int64  `json:"sizeBytes"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
	DurationMs  int    `json:"durationMs,omitempty"`
	Source      string `json:"source"`
	URL         string `json:"url"`
	CreatedAt   string `json:"createdAt"`
}

// Service manages local content-addressed assets and metadata in SQLite.
type Service struct {
	db        *sql.DB
	assetsDir string
	client    *http.Client
}

func NewService(db *sql.DB, assetsDir string) *Service {
	return &Service{
		db:        db,
		assetsDir: assetsDir,
		client:    &http.Client{Timeout: 60 * time.Second},
	}
}

// SaveFromBytes persists an in-memory buffer as a local asset.
func (s *Service) SaveFromBytes(ctx context.Context, data []byte, fileName, mimeType, source string) (*Asset, error) {
	return s.SaveFromReader(ctx, bytes.NewReader(data), fileName, mimeType, source)
}

// SaveFromURL downloads an external media URL and persists it locally so it never expires.
func (s *Service) SaveFromURL(ctx context.Context, rawURL, fallbackExt, source string) (*Asset, error) {
	return s.SaveFromURLWithHeaders(ctx, rawURL, fallbackExt, source, nil)
}

// SaveFromURLWithHeaders downloads an upstream asset with optional request headers (e.g., Bearer auth for /v1/videos/{id}/content).
func (s *Service) SaveFromURLWithHeaders(ctx context.Context, rawURL, fallbackExt, source string, headers map[string]string) (*Asset, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build download request: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download upstream asset: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream asset download returned %d", resp.StatusCode)
	}

	mimeType := strings.Split(resp.Header.Get("Content-Type"), ";")[0]
	mimeType = strings.TrimSpace(mimeType)
	fileName := "generated" + fallbackExt
	return s.SaveFromReader(ctx, resp.Body, fileName, mimeType, source)
}

// SaveFromReader streams content to disk, computes SHA-256, deduplicates physical storage, and stores metadata.
func (s *Service) SaveFromReader(ctx context.Context, r io.Reader, fileName, mimeType, source string) (*Asset, error) {
	if err := os.MkdirAll(s.assetsDir, 0o755); err != nil {
		return nil, fmt.Errorf("ensure assets dir: %w", err)
	}

	tmpFile, err := os.CreateTemp(s.assetsDir, "upload-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		_ = tmpFile.Close()
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	limited := io.LimitReader(r, MaxAssetBytes+1)
	written, err := io.Copy(io.MultiWriter(tmpFile, hasher), limited)
	if err != nil {
		return nil, fmt.Errorf("write temp asset: %w", err)
	}
	if written > MaxAssetBytes {
		return nil, ErrFileTooLarge
	}
	if written == 0 {
		return nil, errors.New("empty asset")
	}

	// Sniff MIME type from first 512 bytes if not provided.
	mimeType = strings.TrimSpace(mimeType)
	if mimeType == "" || mimeType == "application/octet-stream" {
		if _, err := tmpFile.Seek(0, io.SeekStart); err == nil {
			head := make([]byte, 512)
			n, _ := tmpFile.Read(head)
			if n > 0 {
				mimeType = http.DetectContentType(head[:n])
			}
		}
	}
	if err := tmpFile.Close(); err != nil {
		return nil, err
	}

	sum := hex.EncodeToString(hasher.Sum(nil))
	ext := pickExtension(fileName, mimeType)
	relPath := filepath.Join(sum[:2], sum+ext)
	absPath := filepath.Join(s.assetsDir, relPath)

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return nil, fmt.Errorf("create bucket dir: %w", err)
	}
	if _, err := os.Stat(absPath); errors.Is(err, os.ErrNotExist) {
		if err := os.Rename(tmpPath, absPath); err != nil {
			return nil, fmt.Errorf("move asset into store: %w", err)
		}
		cleanupTmp = false
	}

	if strings.TrimSpace(source) == "" {
		source = "upload"
	}
	safeName := filepath.Base(strings.TrimSpace(fileName))
	if safeName == "" || safeName == "." || safeName == string(filepath.Separator) {
		safeName = sum[:12] + ext
	}

	now := time.Now().UTC().Format(time.RFC3339)
	a := &Asset{
		ID:          "ast_" + uuid.NewString(),
		SHA256:      sum,
		MimeType:    mimeType,
		FileName:    safeName,
		StoragePath: filepath.ToSlash(relPath),
		SizeBytes:   written,
		Source:      source,
		CreatedAt:   now,
	}
	a.URL = "/api/v1/assets/" + a.ID + "/content"

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO assets (
			id, sha256, mime_type, file_name, storage_path, size_bytes,
			width, height, duration_ms, source, created_at
		) VALUES (?, ?, ?, ?, ?, ?, 0, 0, 0, ?, ?)
	`, a.ID, a.SHA256, a.MimeType, a.FileName, a.StoragePath, a.SizeBytes, a.Source, a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert asset metadata: %w", err)
	}

	return a, nil
}

// List returns recent assets ordered by created_at desc.
func (s *Service) List(ctx context.Context, limit int) ([]Asset, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sha256, mime_type, file_name, storage_path, size_bytes,
		       width, height, duration_ms, source, created_at
		FROM assets
		ORDER BY created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}
	defer rows.Close()

	items := make([]Asset, 0)
	for rows.Next() {
		var a Asset
		if err := rows.Scan(
			&a.ID, &a.SHA256, &a.MimeType, &a.FileName, &a.StoragePath, &a.SizeBytes,
			&a.Width, &a.Height, &a.DurationMs, &a.Source, &a.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		a.URL = "/api/v1/assets/" + a.ID + "/content"
		items = append(items, a)
	}
	return items, rows.Err()
}

// Get fetches asset metadata by ID.
func (s *Service) Get(ctx context.Context, id string) (*Asset, error) {
	var a Asset
	err := s.db.QueryRowContext(ctx, `
		SELECT id, sha256, mime_type, file_name, storage_path, size_bytes,
		       width, height, duration_ms, source, created_at
		FROM assets WHERE id = ?
	`, id).Scan(
		&a.ID, &a.SHA256, &a.MimeType, &a.FileName, &a.StoragePath, &a.SizeBytes,
		&a.Width, &a.Height, &a.DurationMs, &a.Source, &a.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get asset: %w", err)
	}
	a.URL = "/api/v1/assets/" + a.ID + "/content"
	return &a, nil
}

// FilePath returns the absolute disk path for an asset after validating it stays inside assetsDir.
func (s *Service) FilePath(a *Asset) (string, error) {
	absBase, err := filepath.Abs(s.assetsDir)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(filepath.Join(absBase, filepath.FromSlash(a.StoragePath)))
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absTarget, absBase+string(filepath.Separator)) {
		return "", errors.New("invalid asset path")
	}
	return absTarget, nil
}

// ReadBytes loads an asset's metadata and raw file bytes from disk safely.
func (s *Service) ReadBytes(ctx context.Context, id string) ([]byte, *Asset, error) {
	a, err := s.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	path, err := s.FilePath(a)
	if err != nil {
		return nil, nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open asset file: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, MaxAssetBytes+1))
	if err != nil {
		return nil, nil, fmt.Errorf("read asset file: %w", err)
	}
	if int64(len(data)) > MaxAssetBytes {
		return nil, nil, ErrFileTooLarge
	}
	return data, a, nil
}

// Delete removes an asset metadata row and deletes the underlying file only if no other rows reference it.
func (s *Service) Delete(ctx context.Context, id string) error {
	a, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	if _, err := s.db.ExecContext(ctx, `DELETE FROM assets WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete asset row: %w", err)
	}

	var remaining int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE storage_path = ?`, a.StoragePath).Scan(&remaining); err == nil && remaining == 0 {
		if path, err := s.FilePath(a); err == nil {
			_ = os.Remove(path)
		}
	}
	return nil
}

func pickExtension(fileName, mimeType string) string {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(fileName)))
	if ext != "" && len(ext) <= 10 {
		return ext
	}
	switch strings.ToLower(mimeType) {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/ogg", "audio/opus":
		return ".ogg"
	case "video/mp4":
		return ".mp4"
	}
	if exts, err := mime.ExtensionsByType(mimeType); err == nil && len(exts) > 0 {
		return exts[0]
	}
	return ".bin"
}
