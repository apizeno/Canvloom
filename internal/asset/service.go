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
	"sync"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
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
	HasAlpha    bool   `json:"hasAlpha,omitempty"`
	UsageClass  string `json:"usageClass,omitempty"`
	Verified    *bool  `json:"verified,omitempty"`
	Source      string `json:"source"`
	URL         string `json:"url"`
	CreatedAt   string `json:"createdAt"`
}

// Service manages local content-addressed assets and metadata in SQLite.
type Service struct {
	db        *sql.DB
	assetsDir string
	client    *http.Client
	storageMu sync.Mutex // serializes shared content-addressed file placement and orphan cleanup
}

func NewService(db *sql.DB, assetsDir string) *Service {
	return &Service{
		db:        db,
		assetsDir: assetsDir,
		client:    protocol.NewSafeAssetHTTPClient(false, 45*time.Second),
	}
}

// SaveFromBytes persists an in-memory buffer as a local asset.
func (s *Service) SaveFromBytes(ctx context.Context, data []byte, fileName, mimeType, source string) (*Asset, error) {
	return s.SaveFromReader(ctx, bytes.NewReader(data), fileName, mimeType, source)
}

// SaveWithGovernanceAndRef atomically persists an asset, writes its governance metadata,
// and optionally pins a transactional business reference. Any failure rolls back the DB
// transaction and cleans up newly written orphan files (fail-closed).
func (s *Service) SaveWithGovernanceAndRef(
	ctx context.Context,
	data []byte,
	fileName, mimeType, source string,
	gov *AssetGovernance,
	ref *AssetRef,
	requireMotionRaster bool,
) (*Asset, error) {
	return s.saveFromReaderAtomic(ctx, bytes.NewReader(data), fileName, mimeType, source, gov, ref, requireMotionRaster)
}

// SaveGLBWithGovernanceAndRef validates a binary glTF 2.0 (GLB) 3D asset (structure, resource limits,
// zero external URIs, SHA-256) and atomically persists it with governance metadata and optional ref (fail-closed).
func (s *Service) SaveGLBWithGovernanceAndRef(
	ctx context.Context,
	data []byte,
	fileName, source string,
	gov *AssetGovernance,
	ref *AssetRef,
) (*Asset, *GLBInspection, error) {
	insp, err := ValidateGLB(data)
	if err != nil {
		return nil, nil, err
	}
	name := strings.TrimSpace(fileName)
	if name == "" {
		name = "model.glb"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".glb") {
		name += ".glb"
	}
	if gov == nil {
		gov = &AssetGovernance{
			OriginKind: OriginUserUpload,
			UsageClass: UsageProductionAsset,
			License:    "user_unverified",
		}
	}
	a, err := s.saveFromReaderAtomic(ctx, bytes.NewReader(data), name, GLBMimeType, source, gov, ref, false)
	if err != nil {
		return nil, insp, err
	}
	return a, insp, nil
}

// SaveFromURL downloads an external media URL via SSRF-hardened client and persists it locally so it never expires.
func (s *Service) SaveFromURL(ctx context.Context, rawURL, fallbackExt, source string) (*Asset, error) {
	return s.SaveFromURLWithHeaders(ctx, rawURL, fallbackExt, source, nil)
}

// SaveFromURLForProvider downloads an upstream asset returned by a configured model provider.
// Private/loopback connections are strictly scoped per-hop to the exact origin of providerBaseURL;
// any redirect to a different origin immediately revokes private permission and strips credentials.
func (s *Service) SaveFromURLForProvider(ctx context.Context, rawURL, providerBaseURL, fallbackExt, source string, headers map[string]string) (*Asset, error) {
	return s.SaveFromURLForProviderWithGovernanceAndRef(ctx, rawURL, providerBaseURL, fallbackExt, source, headers, nil, nil, false)
}

// SaveFromURLForProviderWithGovernanceAndRef downloads via origin-scoped SSRF client and atomically
// persists asset + governance + business reference (fail-closed).
func (s *Service) SaveFromURLForProviderWithGovernanceAndRef(
	ctx context.Context,
	rawURL, providerBaseURL, fallbackExt, source string,
	headers map[string]string,
	gov *AssetGovernance,
	ref *AssetRef,
	requireMotionRaster bool,
) (*Asset, error) {
	allowedOrigin := ""
	allowInitialPrivate := false
	if strings.TrimSpace(providerBaseURL) != "" && protocol.SameOrigin(rawURL, providerBaseURL) {
		allowedOrigin = strings.TrimSpace(providerBaseURL)
		allowInitialPrivate = true
	}
	if err := protocol.ValidateOutboundURL(rawURL, allowInitialPrivate); err != nil {
		return nil, fmt.Errorf("blocked upstream asset URL: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build download request: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := s.client
	if allowedOrigin != "" {
		client = protocol.NewSafeOriginScopedAssetClient(allowedOrigin, 45*time.Second)
	}
	resp, err := client.Do(req)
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
	return s.saveFromReaderAtomic(ctx, resp.Body, fileName, mimeType, source, gov, ref, requireMotionRaster)
}

// SaveFromURLWithHeaders downloads an upstream asset with optional request headers (no private hosts allowed).
func (s *Service) SaveFromURLWithHeaders(ctx context.Context, rawURL, fallbackExt, source string, headers map[string]string) (*Asset, error) {
	return s.SaveFromURLForProviderWithGovernanceAndRef(ctx, rawURL, "", fallbackExt, source, headers, nil, nil, false)
}

// SaveFromReader streams content to disk, validates raster images for decode/size/pixel limits,
// computes SHA-256, deduplicates physical storage, and stores metadata atomically (fail-closed).
func (s *Service) SaveFromReader(ctx context.Context, r io.Reader, fileName, mimeType, source string) (*Asset, error) {
	return s.saveFromReaderAtomic(ctx, r, fileName, mimeType, source, nil, nil, false)
}

// SaveFromReaderWithGovernance atomically stores an uploaded stream together with its governance
// metadata in a single SQLite transaction. If an existing asset with identical SHA-256 already carries
// a restricted/unknown license or non-production usage class, this method NEVER silently promotes it.
func (s *Service) SaveFromReaderWithGovernance(ctx context.Context, r io.Reader, fileName, mimeType, source string, gov *AssetGovernance) (*Asset, error) {
	return s.saveFromReaderAtomic(ctx, r, fileName, mimeType, source, gov, nil, false)
}

func (s *Service) saveFromReaderAtomic(
	ctx context.Context,
	r io.Reader,
	fileName, mimeType, source string,
	govOverride *AssetGovernance,
	refOverride *AssetRef,
	requireMotionRaster bool,
) (*Asset, error) {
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

	// Sniff MIME type from first 512 bytes if not provided or generic.
	mimeType = strings.TrimSpace(strings.Split(mimeType, ";")[0])
	head := make([]byte, 512)
	var headLen int
	if _, seekErr := tmpFile.Seek(0, io.SeekStart); seekErr == nil {
		headLen, _ = tmpFile.Read(head)
	}
	sniffed := ""
	if headLen > 0 {
		sniffed = strings.TrimSpace(strings.Split(http.DetectContentType(head[:headLen]), ";")[0])
	}
	if mimeType == "" || mimeType == "application/octet-stream" {
		if sniffed != "" {
			mimeType = sniffed
		}
	}

	// Validate static raster images (PNG/JPEG/WebP/GIF) without breaking audio/video/SVG/other assets.
	var width, height int
	var pixelCount int64
	var hasAlpha bool
	var verified bool
	if requireMotionRaster || isRasterMime(strings.ToLower(mimeType)) || isRasterMime(strings.ToLower(sniffed)) {
		if _, seekErr := tmpFile.Seek(0, io.SeekStart); seekErr != nil {
			return nil, fmt.Errorf("seek temp asset: %w", seekErr)
		}
		rawBytes, readErr := io.ReadAll(io.LimitReader(tmpFile, MaxAssetBytes+1))
		if readErr != nil {
			return nil, fmt.Errorf("read temp asset for inspection: %w", readErr)
		}
		insp, inspErr := InspectImageBytes(rawBytes, mimeType)
		if inspErr != nil {
			return nil, inspErr
		}
		if requireMotionRaster && (!insp.IsStaticRaster || !IsSupportedMotionRasterMime(insp.MimeType)) {
			return nil, fmt.Errorf("%w: unsupported production raster MIME %q (supported: image/png, image/jpeg)", ErrInvalidImage, sniffed)
		}
		if insp.IsStaticRaster {
			mimeType = insp.MimeType
			width = insp.Width
			height = insp.Height
			pixelCount = insp.PixelCount
			hasAlpha = insp.HasAlpha
			verified = IsSupportedMotionRasterMime(insp.MimeType)
		}
	}

	if err := tmpFile.Close(); err != nil {
		return nil, err
	}

	sum := hex.EncodeToString(hasher.Sum(nil))
	ext := pickExtension(fileName, mimeType)
	relPath := filepath.Join(sum[:2], sum+ext)
	absPath := filepath.Join(s.assetsDir, relPath)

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
		Width:       width,
		Height:      height,
		HasAlpha:    hasAlpha,
		Source:      source,
		CreatedAt:   now,
	}
	a.URL = "/api/v1/assets/" + a.ID + "/content"

	// Serialize shared physical file placement + DB commit so concurrent save/delete
	// can never unlink a physical file that another transaction is actively referencing.
	s.storageMu.Lock()
	defer s.storageMu.Unlock()

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return nil, fmt.Errorf("create bucket dir: %w", err)
	}
	movedNewFile := false
	if _, err := os.Stat(absPath); errors.Is(err, os.ErrNotExist) {
		if err := os.Rename(tmpPath, absPath); err != nil {
			return nil, fmt.Errorf("move asset into store: %w", err)
		}
		cleanupTmp = false
		movedNewFile = true
	}

	cleanupMovedIfFailed := func() {
		if !movedNewFile {
			return
		}
		var refs int
		if qErr := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE storage_path = ?`, a.StoragePath).Scan(&refs); qErr == nil && refs == 0 {
			_ = os.Remove(absPath)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		cleanupMovedIfFailed()
		return nil, fmt.Errorf("begin asset insert tx: %w", err)
	}
	txActive := true
	rollbackAndCleanup := func() {
		if txActive {
			_ = tx.Rollback()
			txActive = false
		}
		cleanupMovedIfFailed()
	}
	defer func() {
		if txActive {
			_ = tx.Rollback()
		}
	}()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO assets (
			id, sha256, mime_type, file_name, storage_path, size_bytes,
			width, height, duration_ms, source, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
	`, a.ID, a.SHA256, a.MimeType, a.FileName, a.StoragePath, a.SizeBytes, a.Width, a.Height, a.Source, a.CreatedAt)
	if err != nil {
		rollbackAndCleanup()
		return nil, fmt.Errorf("insert asset metadata: %w", err)
	}

	originKind := OriginUserUpload
	if strings.EqualFold(source, "generated") || strings.HasPrefix(strings.ToLower(source), "ai_") || strings.HasPrefix(strings.ToLower(source), "motion_") {
		originKind = OriginAIGenerated
	}
	usageClass := UsageProductionAsset
	license := "unknown"
	provenanceJSON := "{}"
	govVerified := verified
	if govOverride != nil {
		if strings.TrimSpace(govOverride.OriginKind) != "" {
			originKind = strings.TrimSpace(govOverride.OriginKind)
		}
		if strings.TrimSpace(govOverride.UsageClass) != "" {
			usageClass = strings.TrimSpace(govOverride.UsageClass)
		}
		if strings.TrimSpace(govOverride.License) != "" {
			license = strings.TrimSpace(govOverride.License)
		}
		if strings.TrimSpace(govOverride.ProvenanceJSON) != "" {
			provenanceJSON = strings.TrimSpace(govOverride.ProvenanceJSON)
		}
		govVerified = govOverride.Verified && verified
	}

	// P1-01A Anti-laundering guard on physical SHA-256 deduplication:
	// Uses the single authoritative ClassifyImageLicense allowlist (via LEFT JOIN so missing
	// historical governance rows are also caught fail-closed). Any historical same-SHA-256 asset
	// with an unauthorized/unrecognized/missing license or verified=0 MUST NOT be silently laundered
	// into user_private_use by default upload, while preserving per-channel usageClass isolation.
	if strings.EqualFold(license, "user_private_use") && strings.EqualFold(source, "upload") {
		rows, qErr := tx.QueryContext(ctx, `
			SELECT g.license, g.verified
			FROM assets a
			LEFT JOIN asset_governance g ON g.asset_id = a.id
			WHERE a.sha256 = ? AND a.id != ?
		`, a.SHA256, a.ID)
		if qErr != nil {
			rollbackAndCleanup()
			return nil, fmt.Errorf("check existing sha256 governance: %w", qErr)
		}
		var restrictedLic string
		var hasUnverified bool
		for rows.Next() {
			var licNull sql.NullString
			var verNull sql.NullInt64
			if scanErr := rows.Scan(&licNull, &verNull); scanErr != nil {
				_ = rows.Close()
				rollbackAndCleanup()
				return nil, fmt.Errorf("scan existing sha256 governance: %w", scanErr)
			}
			if !licNull.Valid || !verNull.Valid {
				if restrictedLic == "" {
					restrictedLic = "unknown"
				}
				hasUnverified = true
				continue
			}
			rawLic := strings.TrimSpace(licNull.String)
			if _, ok, _ := ClassifyImageLicense(rawLic); !ok {
				if restrictedLic == "" {
					if rawLic == "" {
						restrictedLic = "unknown"
					} else {
						restrictedLic = rawLic
					}
				}
			}
			if verNull.Int64 == 0 {
				hasUnverified = true
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			rollbackAndCleanup()
			return nil, fmt.Errorf("iterate existing sha256 governance: %w", err)
		}
		_ = rows.Close()
		if restrictedLic != "" {
			license = restrictedLic
		}
		if hasUnverified {
			govVerified = false
		}
	}

	hasAlphaInt := 0
	if hasAlpha {
		hasAlphaInt = 1
	}
	verifiedInt := 0
	if govVerified {
		verifiedInt = 1
	}
	// Fail-closed: governance write error MUST abort the transaction.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO asset_governance (
			asset_id, origin_kind, usage_class, license, has_alpha, pixel_count, verified, provenance_json, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, a.ID, originKind, usageClass, license, hasAlphaInt, pixelCount, verifiedInt, provenanceJSON, now); err != nil {
		rollbackAndCleanup()
		return nil, fmt.Errorf("insert asset governance: %w", err)
	}

	if refOverride != nil {
		refType := strings.TrimSpace(refOverride.RefType)
		if refType == "" {
			refType = "project_node"
		}
		refUsage := strings.TrimSpace(refOverride.UsageClass)
		if refUsage == "" {
			refUsage = usageClass
		}
		ownerID := strings.TrimSpace(refOverride.OwnerID)
		if ownerID == "" {
			ownerID = strings.TrimSpace(refOverride.ProjectID)
		}
		refID := refOverride.ID
		if refID == "" {
			refID = "aref_" + uuid.NewString()
		}
		var projParam any
		if strings.TrimSpace(refOverride.ProjectID) != "" {
			projParam = strings.TrimSpace(refOverride.ProjectID)
		}
		// Fail-closed: business reference write error MUST abort the transaction.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO asset_refs (id, asset_id, project_id, node_id, ref_type, owner_id, usage_class, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, refID, a.ID, projParam, refOverride.NodeID, refType, ownerID, refUsage, now); err != nil {
			rollbackAndCleanup()
			return nil, fmt.Errorf("insert asset reference: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		rollbackAndCleanup()
		return nil, fmt.Errorf("commit asset insert: %w", err)
	}
	txActive = false

	a.UsageClass = usageClass
	vCopy := govVerified
	a.Verified = &vCopy
	return a, nil
}

// SetGovernance updates or inserts 1:1 governance/provenance metadata for an existing asset.
func (s *Service) SetGovernance(ctx context.Context, gov AssetGovernance) error {
	if strings.TrimSpace(gov.AssetID) == "" {
		return errors.New("assetId is required")
	}
	if strings.TrimSpace(gov.OriginKind) == "" {
		gov.OriginKind = OriginUserUpload
	}
	if strings.TrimSpace(gov.UsageClass) == "" {
		gov.UsageClass = UsageProductionAsset
	}
	if strings.TrimSpace(gov.License) == "" {
		gov.License = "unknown"
	}
	if strings.TrimSpace(gov.ProvenanceJSON) == "" {
		gov.ProvenanceJSON = "{}"
	}
	hasAlphaInt := 0
	if gov.HasAlpha {
		hasAlphaInt = 1
	}
	verifiedInt := 0
	if gov.Verified {
		verifiedInt = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO asset_governance (
			asset_id, origin_kind, usage_class, license, has_alpha, pixel_count, verified, provenance_json, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(asset_id) DO UPDATE SET
			origin_kind = excluded.origin_kind,
			usage_class = excluded.usage_class,
			license = excluded.license,
			has_alpha = excluded.has_alpha,
			pixel_count = CASE WHEN excluded.pixel_count > 0 THEN excluded.pixel_count ELSE asset_governance.pixel_count END,
			verified = excluded.verified,
			provenance_json = excluded.provenance_json,
			updated_at = excluded.updated_at
	`, gov.AssetID, gov.OriginKind, gov.UsageClass, gov.License, hasAlphaInt, gov.PixelCount, verifiedInt, gov.ProvenanceJSON, now)
	return err
}

// GetGovernance retrieves 1:1 governance metadata for an asset.
func (s *Service) GetGovernance(ctx context.Context, assetID string) (*AssetGovernance, error) {
	var g AssetGovernance
	var hasAlphaInt, verifiedInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT asset_id, origin_kind, usage_class, license, has_alpha, pixel_count, verified, provenance_json, updated_at
		FROM asset_governance WHERE asset_id = ?
	`, assetID).Scan(
		&g.AssetID, &g.OriginKind, &g.UsageClass, &g.License,
		&hasAlphaInt, &g.PixelCount, &verifiedInt, &g.ProvenanceJSON, &g.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	g.HasAlpha = hasAlphaInt != 0
	g.Verified = verifiedInt != 0
	return &g, nil
}

// AddRef transactionally registers a business reference (project node, motion run/revision, subject)
// protecting the asset from destructive deletion.
func (s *Service) AddRef(ctx context.Context, ref AssetRef) (*AssetRef, error) {
	if strings.TrimSpace(ref.AssetID) == "" {
		return nil, errors.New("assetId is required")
	}
	if strings.TrimSpace(ref.RefType) == "" {
		ref.RefType = "project_node"
	}
	if strings.TrimSpace(ref.UsageClass) == "" {
		ref.UsageClass = UsageProductionAsset
	}
	if strings.TrimSpace(ref.OwnerID) == "" {
		ref.OwnerID = ref.ProjectID
	}
	if ref.ID == "" {
		ref.ID = "aref_" + uuid.NewString()
	}
	if ref.CreatedAt == "" {
		ref.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	var projParam any
	if strings.TrimSpace(ref.ProjectID) != "" {
		projParam = strings.TrimSpace(ref.ProjectID)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO asset_refs (id, asset_id, project_id, node_id, ref_type, owner_id, usage_class, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, ref.ID, ref.AssetID, projParam, ref.NodeID, ref.RefType, ref.OwnerID, ref.UsageClass, ref.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert asset ref: %w", err)
	}
	return &ref, nil
}

// AddRefsBatch atomically inserts multiple business asset references inside a single SQLite transaction (P1-17).
// Either every reference in the batch is committed or none are, leaving historical refs completely untouched.
func (s *Service) AddRefsBatch(ctx context.Context, refs []AssetRef) error {
	if len(refs) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin asset refs batch tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339)
	for i := range refs {
		ref := refs[i]
		if strings.TrimSpace(ref.AssetID) == "" {
			return fmt.Errorf("refs[%d]: assetId is required", i)
		}
		if strings.TrimSpace(ref.RefType) == "" {
			ref.RefType = "project_node"
		}
		if strings.TrimSpace(ref.UsageClass) == "" {
			ref.UsageClass = UsageProductionAsset
		}
		if strings.TrimSpace(ref.OwnerID) == "" {
			ref.OwnerID = ref.ProjectID
		}
		if ref.ID == "" {
			ref.ID = "aref_" + uuid.NewString()
		}
		if ref.CreatedAt == "" {
			ref.CreatedAt = now
		}
		var projParam any
		if strings.TrimSpace(ref.ProjectID) != "" {
			projParam = strings.TrimSpace(ref.ProjectID)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO asset_refs (id, asset_id, project_id, node_id, ref_type, owner_id, usage_class, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, ref.ID, ref.AssetID, projParam, ref.NodeID, ref.RefType, ref.OwnerID, ref.UsageClass, ref.CreatedAt); err != nil {
			return fmt.Errorf("insert batch asset ref[%d] (%s): %w", i, ref.AssetID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit asset refs batch tx: %w", err)
	}
	return nil
}

// ReassignRefsOwner transactionally rebinds provisional references (e.g. pendingRunOwnerID)
// to the finalized run/revision owner ID.
func (s *Service) ReassignRefsOwner(ctx context.Context, refType, oldOwnerID, newOwnerID string) error {
	if strings.TrimSpace(oldOwnerID) == "" || strings.TrimSpace(newOwnerID) == "" {
		return errors.New("oldOwnerID and newOwnerID are required")
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE asset_refs SET owner_id = ? WHERE ref_type = ? AND owner_id = ?
	`, strings.TrimSpace(newOwnerID), strings.TrimSpace(refType), strings.TrimSpace(oldOwnerID))
	return err
}

// RemoveRefsByOwner removes all business references belonging to a specific (refType, ownerID).
func (s *Service) RemoveRefsByOwner(ctx context.Context, refType, ownerID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM asset_refs WHERE ref_type = ? AND owner_id = ?`, refType, ownerID)
	return err
}

// RemoveRefsByOwnerExceptAssets removes provisional references for unused assets under (refType, ownerID)
// while preserving active references for assets actually bound into the finalized piece (P0-07).
func (s *Service) RemoveRefsByOwnerExceptAssets(ctx context.Context, refType, ownerID string, keepAssetIDs []string) error {
	if len(keepAssetIDs) == 0 {
		return s.RemoveRefsByOwner(ctx, refType, ownerID)
	}
	placeholders := make([]string, len(keepAssetIDs))
	args := make([]any, 0, len(keepAssetIDs)+2)
	args = append(args, refType, ownerID)
	for i, id := range keepAssetIDs {
		placeholders[i] = "?"
		args = append(args, id)
	}
	q := fmt.Sprintf(`DELETE FROM asset_refs WHERE ref_type = ? AND owner_id = ? AND asset_id NOT IN (%s)`, strings.Join(placeholders, ","))
	_, err := s.db.ExecContext(ctx, q, args...)
	return err
}

// ListRefs returns all active business references for an asset.
func (s *Service) ListRefs(ctx context.Context, assetID string) ([]AssetRef, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, asset_id, COALESCE(project_id, ''), node_id, ref_type, owner_id, usage_class, created_at
		FROM asset_refs WHERE asset_id = ? ORDER BY created_at ASC
	`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AssetRef, 0)
	for rows.Next() {
		var r AssetRef
		if err := rows.Scan(&r.ID, &r.AssetID, &r.ProjectID, &r.NodeID, &r.RefType, &r.OwnerID, &r.UsageClass, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// List returns recent assets ordered by created_at desc.
func (s *Service) List(ctx context.Context, limit int) ([]Asset, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.sha256, a.mime_type, a.file_name, a.storage_path, a.size_bytes,
		       a.width, a.height, a.duration_ms, COALESCE(g.has_alpha, 0),
		       COALESCE(g.usage_class, ''), g.verified, a.source, a.created_at
		FROM assets a
		LEFT JOIN asset_governance g ON g.asset_id = a.id
		ORDER BY a.created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}
	defer rows.Close()

	items := make([]Asset, 0)
	for rows.Next() {
		var a Asset
		var hasAlphaInt int
		var verifiedNull sql.NullInt64
		if err := rows.Scan(
			&a.ID, &a.SHA256, &a.MimeType, &a.FileName, &a.StoragePath, &a.SizeBytes,
			&a.Width, &a.Height, &a.DurationMs, &hasAlphaInt,
			&a.UsageClass, &verifiedNull, &a.Source, &a.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		a.HasAlpha = hasAlphaInt != 0
		if verifiedNull.Valid {
			v := verifiedNull.Int64 != 0
			a.Verified = &v
		}
		a.URL = "/api/v1/assets/" + a.ID + "/content"
		items = append(items, a)
	}
	return items, rows.Err()
}

// Get fetches asset metadata by ID.
func (s *Service) Get(ctx context.Context, id string) (*Asset, error) {
	var a Asset
	var hasAlphaInt int
	var verifiedNull sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT a.id, a.sha256, a.mime_type, a.file_name, a.storage_path, a.size_bytes,
		       a.width, a.height, a.duration_ms, COALESCE(g.has_alpha, 0),
		       COALESCE(g.usage_class, ''), g.verified, a.source, a.created_at
		FROM assets a
		LEFT JOIN asset_governance g ON g.asset_id = a.id
		WHERE a.id = ?
	`, id).Scan(
		&a.ID, &a.SHA256, &a.MimeType, &a.FileName, &a.StoragePath, &a.SizeBytes,
		&a.Width, &a.Height, &a.DurationMs, &hasAlphaInt,
		&a.UsageClass, &verifiedNull, &a.Source, &a.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get asset: %w", err)
	}
	a.HasAlpha = hasAlphaInt != 0
	if verifiedNull.Valid {
		v := verifiedNull.Int64 != 0
		a.Verified = &v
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

// Delete removes an asset metadata row transactionally ONLY when zero active business references exist
// (asset_refs and subjects.asset_id). Returns ErrAssetInUse (HTTP 409) when referenced; no force bypass.
func (s *Service) Delete(ctx context.Context, id string) error {
	s.storageMu.Lock()
	defer s.storageMu.Unlock()

	a, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete asset tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var refCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM asset_refs WHERE asset_id = ?`, id).Scan(&refCount); err != nil {
		return fmt.Errorf("check asset_refs: %w", err)
	}
	if refCount > 0 {
		return fmt.Errorf("%w: %d active asset_refs", ErrAssetInUse, refCount)
	}

	var subjectCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM subjects WHERE asset_id = ?`, id).Scan(&subjectCount); err == nil && subjectCount > 0 {
		return fmt.Errorf("%w: referenced by %d subject(s)", ErrAssetInUse, subjectCount)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM assets WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete asset row: %w", err)
	}

	var remaining int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE storage_path = ?`, a.StoragePath).Scan(&remaining); err != nil {
		return fmt.Errorf("check remaining storage refs: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete asset tx: %w", err)
	}

	if remaining == 0 {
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
