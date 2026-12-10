package project

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
)

const (
	ExportSchemaVersion  = "0.1"
	MaxImportZipBytes    = 50 * 1024 * 1024  // 50 MiB compressed
	MaxImportUnpackBytes = 100 * 1024 * 1024 // 100 MiB uncompressed total
	MaxImportFileCount   = 200
)

type ExportManifest struct {
	SchemaVersion string              `json:"schemaVersion"`
	ProjectName   string              `json:"projectName"`
	Description   string              `json:"description"`
	ExportedAt    string              `json:"exportedAt"`
	Assets        []ExportAssetRecord `json:"assets"`
}

type ExportAssetRecord struct {
	ID       string `json:"id"`
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
	ZipPath  string `json:"zipPath"`
}

// ExportZip writes a portable .canvloom.zip containing manifest.json, sanitized canvas.json
// (with zero API keys or provider bindings), and referenced local media assets.
func (s *Service) ExportZip(ctx context.Context, projectID string, assets *asset.Service, w io.Writer) error {
	proj, err := s.Get(ctx, projectID)
	if err != nil {
		return err
	}

	sanitizedCanvas, assetIDs, err := sanitizeCanvasForExport(proj.Canvas)
	if err != nil {
		return fmt.Errorf("sanitize canvas: %w", err)
	}

	zw := zip.NewWriter(w)
	defer zw.Close()

	manifest := ExportManifest{
		SchemaVersion: ExportSchemaVersion,
		ProjectName:   proj.Name,
		Description:   proj.Description,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Assets:        make([]ExportAssetRecord, 0, len(assetIDs)),
	}

	// Package referenced local assets.
	if assets != nil {
		for _, assetID := range assetIDs {
			a, err := assets.Get(ctx, assetID)
			if err != nil {
				continue
			}
			diskPath, err := assets.FilePath(a)
			if err != nil {
				continue
			}
			f, err := os.Open(diskPath)
			if err != nil {
				continue
			}
			zipPath := "assets/" + a.ID + path.Ext(a.FileName)
			entry, err := zw.Create(zipPath)
			if err != nil {
				_ = f.Close()
				return err
			}
			_, copyErr := io.Copy(entry, f)
			_ = f.Close()
			if copyErr != nil {
				return copyErr
			}
			manifest.Assets = append(manifest.Assets, ExportAssetRecord{
				ID:       a.ID,
				FileName: a.FileName,
				MimeType: a.MimeType,
				ZipPath:  zipPath,
			})
		}
	}

	// Write canvas.json
	canvasEntry, err := zw.Create("canvas.json")
	if err != nil {
		return err
	}
	if _, err := canvasEntry.Write(sanitizedCanvas); err != nil {
		return err
	}

	// Write manifest.json
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	manifestEntry, err := zw.Create("manifest.json")
	if err != nil {
		return err
	}
	if _, err := manifestEntry.Write(manifestBytes); err != nil {
		return err
	}

	return zw.Close()
}

// ImportZip validates a .canvloom.zip archive against path traversal & zip bombs,
// restores packaged assets into local storage, remaps asset references, and creates a new project.
func (s *Service) ImportZip(ctx context.Context, rawZip []byte, assets *asset.Service) (*Project, error) {
	if len(rawZip) == 0 {
		return nil, errors.New("empty archive")
	}
	if len(rawZip) > MaxImportZipBytes {
		return nil, errors.New("archive exceeds maximum allowed size")
	}

	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		return nil, fmt.Errorf("invalid zip archive: %w", err)
	}
	if len(zr.File) > MaxImportFileCount {
		return nil, errors.New("archive contains too many files")
	}

	entries := make(map[string]*zip.File, len(zr.File))
	var totalUnpacked uint64
	for _, f := range zr.File {
		if err := validateZipEntryName(f.Name); err != nil {
			return nil, err
		}
		totalUnpacked += f.UncompressedSize64
		if totalUnpacked > MaxImportUnpackBytes {
			return nil, errors.New("uncompressed archive exceeds safety limit")
		}
		entries[f.Name] = f
	}

	manifestFile, ok := entries["manifest.json"]
	if !ok {
		return nil, errors.New("archive missing manifest.json")
	}
	canvasFile, ok := entries["canvas.json"]
	if !ok {
		return nil, errors.New("archive missing canvas.json")
	}

	manifestBytes, err := readZipFileLimited(manifestFile, 2*1024*1024)
	if err != nil {
		return nil, err
	}
	var manifest ExportManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("invalid manifest.json: %w", err)
	}

	canvasBytes, err := readZipFileLimited(canvasFile, 10*1024*1024)
	if err != nil {
		return nil, err
	}

	// Restore assets and build oldID -> newAsset mapping.
	idMap := make(map[string]*asset.Asset)
	if assets != nil {
		for _, rec := range manifest.Assets {
			zf, exists := entries[rec.ZipPath]
			if !exists {
				continue
			}
			data, err := readZipFileLimited(zf, asset.MaxAssetBytes)
			if err != nil {
				return nil, err
			}
			saved, err := assets.SaveFromBytes(ctx, data, rec.FileName, rec.MimeType, "import")
			if err != nil {
				return nil, fmt.Errorf("restore asset %s: %w", rec.FileName, err)
			}
			idMap[rec.ID] = saved
		}
	}

	remappedCanvas, err := remapImportedCanvas(canvasBytes, idMap)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(manifest.ProjectName)
	if name == "" {
		name = "Imported Canvas"
	} else {
		name = name + " (Imported)"
	}

	return s.Create(ctx, name, manifest.Description, remappedCanvas)
}

func validateZipEntryName(name string) error {
	clean := strings.ReplaceAll(name, "\\", "/")
	if clean == "" || strings.HasPrefix(clean, "/") || strings.Contains(clean, "..") {
		return fmt.Errorf("unsafe zip entry path: %q", name)
	}
	if strings.Contains(clean, ":") {
		return fmt.Errorf("unsafe zip entry drive prefix: %q", name)
	}
	return nil
}

func readZipFileLimited(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("zip entry %q exceeds size limit", f.Name)
	}
	return data, nil
}

func sanitizeCanvasForExport(raw json.RawMessage) ([]byte, []string, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, err
	}

	seenAssets := make(map[string]struct{})
	assetIDs := make([]string, 0)

	if nodesRaw, ok := doc["nodes"].([]any); ok {
		for _, item := range nodesRaw {
			node, ok := item.(map[string]any)
			if !ok {
				continue
			}
			data, ok := node["data"].(map[string]any)
			if !ok {
				continue
			}
			// Strip local provider/channel/key bindings so exports never leak environment-specific refs.
			delete(data, "providerId")
			delete(data, "channelId")
			delete(data, "apiKey")

			if aid, ok := data["assetId"].(string); ok && strings.TrimSpace(aid) != "" {
				if _, exists := seenAssets[aid]; !exists {
					seenAssets[aid] = struct{}{}
					assetIDs = append(assetIDs, aid)
				}
			}
		}
	}

	out, err := json.MarshalIndent(doc, "", "  ")
	return out, assetIDs, err
}

func remapImportedCanvas(raw []byte, idMap map[string]*asset.Asset) (json.RawMessage, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid canvas.json: %w", err)
	}

	if nodesRaw, ok := doc["nodes"].([]any); ok {
		for _, item := range nodesRaw {
			node, ok := item.(map[string]any)
			if !ok {
				continue
			}
			data, ok := node["data"].(map[string]any)
			if !ok {
				continue
			}
			delete(data, "providerId")
			delete(data, "channelId")
			delete(data, "apiKey")
			// Ensure imported nodes never appear stuck in a running state.
			if status, ok := data["status"].(string); ok && (status == "streaming" || status == "running" || status == "queued" || status == "polling") {
				data["status"] = "idle"
			}

			if oldID, ok := data["assetId"].(string); ok && oldID != "" {
				if newAsset, found := idMap[oldID]; found {
					data["assetId"] = newAsset.ID
					data["assetUrl"] = newAsset.URL
				}
			}
		}
	}

	out, err := json.Marshal(doc)
	return json.RawMessage(out), err
}
