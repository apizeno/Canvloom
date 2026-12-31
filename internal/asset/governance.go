package asset

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
)

var (
	ErrAssetInUse    = errors.New("asset is actively referenced and cannot be deleted")
	ErrInvalidImage  = errors.New("invalid or corrupted image asset")
	ErrImageTooLarge = errors.New("image dimensions or pixel count exceed maximum allowed limit")
)

const (
	MaxImageDimension = 8192
	MaxImagePixels    = 33_554_432 // ~33.5 MP ceiling to guard against decompression bombs

	UsageProductionAsset     = "production_asset"
	UsageReferenceOnly       = "reference_only"
	UsageSubjectAnchor       = "subject_anchor"
	UsageIntermediateDiscard = "intermediate_discarded"

	OriginUserUpload       = "user_upload"
	OriginSubjectLibrary   = "subject_library"
	OriginAIGenerated      = "ai_generated"
	OriginCuratedReference = "curated_reference"
	OriginProceduralRaster = "procedural_rasterized"
)

// AssetGovernance decouples asset governance & provenance metadata from raw file storage.
type AssetGovernance struct {
	AssetID        string `json:"assetId"`
	OriginKind     string `json:"originKind"`
	UsageClass     string `json:"usageClass"`
	License        string `json:"license"`
	HasAlpha       bool   `json:"hasAlpha"`
	PixelCount     int64  `json:"pixelCount"`
	Verified       bool   `json:"verified"`
	ProvenanceJSON string `json:"provenanceJson,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
}

// AssetRef represents a transactional business reference protecting an asset from destructive deletion.
type AssetRef struct {
	ID         string `json:"id"`
	AssetID    string `json:"assetId"`
	ProjectID  string `json:"projectId,omitempty"`
	NodeID     string `json:"nodeId,omitempty"`
	RefType    string `json:"refType"`    // project_node | motion_run | motion_revision | subject
	OwnerID    string `json:"ownerId"`    // project/run/revision/subject ID
	UsageClass string `json:"usageClass"` // production_asset | reference_only | subject_anchor
	CreatedAt  string `json:"createdAt,omitempty"`
}

// ImageInspection captures verified image metadata from raw bytes.
type ImageInspection struct {
	IsStaticRaster bool
	MimeType       string
	Width          int
	Height         int
	PixelCount     int64
	HasAlpha       bool
}

// ClassifyImageLicense is the single authoritative allowlist classifier for production image
// licenses shared by asset upload anti-laundering, template selection/instantiation, and
// template Local Patch replace_asset gates.
// Explicitly separates public redistribution, commercial license, and local private use;
// any empty, unknown, restricted, non-commercial, or unrecognized license string is rejected.
func ClassifyImageLicense(lic string) (scope string, authorized bool, publicRedistribution bool) {
	low := strings.ToLower(strings.TrimSpace(lic))
	switch low {
	case "mit", "cc0-1.0", "cc0", "apache-2.0", "bsd-3-clause", "bsd-2-clause", "isc", "public_domain", "original_generated":
		return "public_redistribution", true, true
	case "commercial_licensed", "royalty_free_commercial":
		return "commercial_licensed", true, false
	case "user_private_use", "user_owned", "user_uploaded", "user_confirmed_at_upload":
		return "local_private_use", true, false
	default:
		return "unauthorized", false, false
	}
}

// IsSupportedMotionRasterMime reports whether a MIME type is a fully pixel-decoded static raster
// format admitted for Q7 M1-M2 Motion production assets.
// Note: WebP currently only has zero-dependency header inspection (not full pixel decode),
// so it is intentionally excluded from Motion production admission until full decoding is added.
func IsSupportedMotionRasterMime(mimeType string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/png", "image/jpeg":
		return true
	default:
		return false
	}
}

// InspectImageBytes validates static raster images (PNG, JPEG, WebP, GIF) for real MIME,
// decode integrity, dimensions, pixel-count limits, and alpha presence.
// Non-raster assets (audio, video, SVG, JSON, etc.) return IsStaticRaster=false without error
// so existing non-image asset workflows are never broken.
// Valid solid-color or transparent-background images are explicitly allowed.
func InspectImageBytes(data []byte, declaredMime string) (ImageInspection, error) {
	if len(data) == 0 {
		return ImageInspection{}, errors.New("empty asset")
	}

	sniffed := strings.ToLower(strings.TrimSpace(strings.Split(http.DetectContentType(data), ";")[0]))
	declared := strings.ToLower(strings.TrimSpace(strings.Split(declaredMime, ";")[0]))

	// Identify static raster images by magic bytes or declared raster MIME.
	isRaster := isRasterMime(sniffed) || isRasterMime(declared)
	if !isRaster {
		return ImageInspection{IsStaticRaster: false, MimeType: declared}, nil
	}

	// Reject mismatched active/text payload masquerading as a raster image.
	if !isRasterMime(sniffed) {
		return ImageInspection{}, fmt.Errorf("%w: declared %q but detected %q", ErrInvalidImage, declared, sniffed)
	}

	switch sniffed {
	case "image/webp":
		w, h, hasAlpha, err := parseWebPHeader(data)
		if err != nil {
			return ImageInspection{}, fmt.Errorf("%w: %v", ErrInvalidImage, err)
		}
		if err := validateDimensions(w, h); err != nil {
			return ImageInspection{}, err
		}
		return ImageInspection{
			IsStaticRaster: true,
			MimeType:       "image/webp",
			Width:          w,
			Height:         h,
			PixelCount:     int64(w) * int64(h),
			HasAlpha:       hasAlpha,
		}, nil

	case "image/png", "image/jpeg", "image/gif":
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInspection{}, fmt.Errorf("%w: %v", ErrInvalidImage, err)
		}
		if err := validateDimensions(cfg.Width, cfg.Height); err != nil {
			return ImageInspection{}, err
		}
		// Full decode verification ensures truncated/corrupted payloads are caught before persistence.
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return ImageInspection{}, fmt.Errorf("%w: decode failed: %v", ErrInvalidImage, err)
		}
		hasAlpha := sniffed != "image/jpeg" && imageHasAlphaChannel(img)
		return ImageInspection{
			IsStaticRaster: true,
			MimeType:       sniffed,
			Width:          cfg.Width,
			Height:         cfg.Height,
			PixelCount:     int64(cfg.Width) * int64(cfg.Height),
			HasAlpha:       hasAlpha,
		}, nil
	default:
		return ImageInspection{IsStaticRaster: false, MimeType: sniffed}, nil
	}
}

func isRasterMime(m string) bool {
	switch m {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return true
	default:
		return false
	}
}

func validateDimensions(w, h int) error {
	if w <= 0 || h <= 0 {
		return fmt.Errorf("%w: invalid dimensions %dx%d", ErrInvalidImage, w, h)
	}
	if w > MaxImageDimension || h > MaxImageDimension {
		return fmt.Errorf("%w: %dx%d exceeds max dimension %d", ErrImageTooLarge, w, h, MaxImageDimension)
	}
	pixels := int64(w) * int64(h)
	if pixels > MaxImagePixels {
		return fmt.Errorf("%w: %d pixels exceeds limit %d", ErrImageTooLarge, pixels, MaxImagePixels)
	}
	return nil
}

func imageHasAlphaChannel(img image.Image) bool {
	switch v := img.(type) {
	case *image.NRGBA, *image.NRGBA64, *image.RGBA, *image.RGBA64, *image.Alpha, *image.Alpha16:
		return true
	case *image.Paletted:
		for _, c := range v.Palette {
			if _, _, _, a := c.RGBA(); a < 0xffff {
				return true
			}
		}
		return false
	default:
		return img.ColorModel() == color.NRGBAModel || img.ColorModel() == color.RGBAModel
	}
}

// parseWebPHeader validates RIFF/WEBP container and parses VP8 / VP8L / VP8X dimensions & alpha flag
// using zero external dependencies.
func parseWebPHeader(data []byte) (width, height int, hasAlpha bool, err error) {
	if len(data) < 30 {
		return 0, 0, false, errors.New("webp truncated header")
	}
	if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, false, errors.New("invalid webp signature")
	}
	chunk := string(data[12:16])
	switch chunk {
	case "VP8X":
		flags := data[20]
		hasAlpha = (flags & 0x10) != 0
		w := 1 + int(data[24]) | (int(data[25]) << 8) | (int(data[26]) << 16)
		h := 1 + int(data[27]) | (int(data[28]) << 8) | (int(data[29]) << 16)
		return w, h, hasAlpha, nil
	case "VP8L":
		if data[20] != 0x2f {
			return 0, 0, false, errors.New("invalid VP8L signature byte")
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		w := int(bits&0x3fff) + 1
		h := int((bits>>14)&0x3fff) + 1
		hasAlpha = ((bits >> 28) & 1) != 0
		return w, h, hasAlpha, nil
	case "VP8 ":
		if data[23] != 0x9d || data[24] != 0x01 || data[25] != 0x2a {
			return 0, 0, false, errors.New("invalid VP8 keyframe sync code")
		}
		w := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
		h := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
		return w, h, false, nil
	default:
		return 0, 0, false, fmt.Errorf("unsupported webp chunk %q", chunk)
	}
}
