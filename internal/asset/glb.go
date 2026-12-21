package asset

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	GLBMimeType         = "model/gltf-binary"
	glbMagic            = 0x46546C67 // "glTF"
	glbVersion2         = 2
	glbChunkTypeJSON    = 0x4E4F534A // "JSON"
	glbChunkTypeBIN     = 0x004E4942 // "BIN\0"
	MaxGLBBytes         = 20 * 1024 * 1024
	MaxGLBNodes         = 256
	MaxGLBMeshes        = 128
	MaxGLBMaterials     = 64
	MaxGLBTextures      = 32
	MaxGLBTotalVertices = 500_000
)

var (
	ErrInvalidGLB = errors.New("invalid GLB 3D asset")
)

// GLBInspection captures deterministic structural & security audit metrics for a binary GLB 2.0 file.
type GLBInspection struct {
	SizeBytes     int64    `json:"sizeBytes"`
	SHA256        string   `json:"sha256"`
	Version       uint32   `json:"version"`
	AssetVersion  string   `json:"assetVersion"`
	Generator     string   `json:"generator,omitempty"`
	NodeCount     int      `json:"nodeCount"`
	MeshCount     int      `json:"meshCount"`
	MaterialCount int      `json:"materialCount"`
	TextureCount  int      `json:"textureCount"`
	VertexCount   int      `json:"vertexCount"`
	NodeNames     []string `json:"nodeNames,omitempty"`
	SelfContained bool     `json:"selfContained"`
}

type gltfRoot struct {
	Asset struct {
		Version   string `json:"version"`
		Generator string `json:"generator"`
	} `json:"asset"`
	ExtensionsRequired []string `json:"extensionsRequired"`
	Nodes              []struct {
		Name string `json:"name"`
	} `json:"nodes"`
	Meshes []struct {
		Name       string `json:"name"`
		Primitives []struct {
			Attributes map[string]int `json:"attributes"`
		} `json:"primitives"`
	} `json:"meshes"`
	Accessors []struct {
		Count int `json:"count"`
	} `json:"accessors"`
	Materials []struct {
		Name string `json:"name"`
	} `json:"materials"`
	Textures []struct {
		Source *int `json:"source"`
	} `json:"textures"`
	Images []struct {
		URI        string `json:"uri"`
		MimeType   string `json:"mimeType"`
		BufferView *int   `json:"bufferView"`
	} `json:"images"`
	Buffers []struct {
		URI        string `json:"uri"`
		ByteLength int    `json:"byteLength"`
	} `json:"buffers"`
}

// IsSupportedMotionGLBMime reports whether mime is a governed self-contained GLB 3D asset.
func IsSupportedMotionGLBMime(m string) bool {
	return strings.EqualFold(strings.TrimSpace(m), GLBMimeType)
}

// ValidateGLB performs strict structural, resource-limit, and zero-external-URI security validation
// on a binary glTF 2.0 (GLB) payload. Any malformed header, truncated chunk, external URI,
// unsupported required extension, or resource-limit violation fails closed.
func ValidateGLB(data []byte) (*GLBInspection, error) {
	if len(data) < 20 {
		return nil, fmt.Errorf("%w: file too small (%d bytes)", ErrInvalidGLB, len(data))
	}
	if len(data) > MaxGLBBytes {
		return nil, fmt.Errorf("%w: file size %d exceeds %d byte limit", ErrInvalidGLB, len(data), MaxGLBBytes)
	}
	magic := binary.LittleEndian.Uint32(data[0:4])
	version := binary.LittleEndian.Uint32(data[4:8])
	declaredLen := binary.LittleEndian.Uint32(data[8:12])
	if magic != glbMagic {
		return nil, fmt.Errorf("%w: invalid GLB magic 0x%08x", ErrInvalidGLB, magic)
	}
	if version != glbVersion2 {
		return nil, fmt.Errorf("%w: unsupported GLB version %d (only glTF 2.0 is supported)", ErrInvalidGLB, version)
	}
	if int(declaredLen) != len(data) {
		return nil, fmt.Errorf("%w: header length %d does not match actual size %d", ErrInvalidGLB, declaredLen, len(data))
	}

	// Parse chunk 0 (mandatory JSON chunk).
	jsonChunkLen := binary.LittleEndian.Uint32(data[12:16])
	jsonChunkType := binary.LittleEndian.Uint32(data[16:20])
	if jsonChunkType != glbChunkTypeJSON {
		return nil, fmt.Errorf("%w: first chunk must be JSON (0x%08x), got 0x%08x", ErrInvalidGLB, glbChunkTypeJSON, jsonChunkType)
	}
	jsonEnd := uint64(20) + uint64(jsonChunkLen)
	if jsonChunkLen == 0 || jsonEnd > uint64(len(data)) {
		return nil, fmt.Errorf("%w: JSON chunk length %d out of bounds", ErrInvalidGLB, jsonChunkLen)
	}
	jsonBytes := data[20:jsonEnd]

	// Validate optional subsequent chunks (only single BIN chunk allowed in self-contained GLB).
	offset := jsonEnd
	binChunkCount := 0
	var binChunkLen uint32
	for offset < uint64(len(data)) {
		if offset+8 > uint64(len(data)) {
			return nil, fmt.Errorf("%w: truncated trailing chunk header at offset %d", ErrInvalidGLB, offset)
		}
		cLen := binary.LittleEndian.Uint32(data[offset : offset+4])
		cType := binary.LittleEndian.Uint32(data[offset+4 : offset+8])
		cEnd := offset + 8 + uint64(cLen)
		if cEnd > uint64(len(data)) {
			return nil, fmt.Errorf("%w: chunk 0x%08x length %d exceeds file bounds", ErrInvalidGLB, cType, cLen)
		}
		if cType == glbChunkTypeBIN {
			binChunkCount++
			binChunkLen = cLen
		}
		offset = cEnd
	}
	if binChunkCount > 1 {
		return nil, fmt.Errorf("%w: multiple BIN chunks (%d) are not allowed", ErrInvalidGLB, binChunkCount)
	}

	var root gltfRoot
	if err := json.Unmarshal(jsonBytes, &root); err != nil {
		return nil, fmt.Errorf("%w: invalid glTF JSON chunk: %v", ErrInvalidGLB, err)
	}
	if !strings.HasPrefix(strings.TrimSpace(root.Asset.Version), "2.") {
		return nil, fmt.Errorf("%w: unsupported glTF asset.version %q (must be 2.x)", ErrInvalidGLB, root.Asset.Version)
	}
	if len(root.ExtensionsRequired) > 0 {
		return nil, fmt.Errorf("%w: required glTF extensions %v are not permitted in M4.5-C2 self-contained GLB profile", ErrInvalidGLB, root.ExtensionsRequired)
	}

	// Enforce strict self-contained policy: ZERO external URIs (network or local file paths) in buffers or images.
	for i, buf := range root.Buffers {
		if strings.TrimSpace(buf.URI) != "" {
			return nil, fmt.Errorf("%w: buffer[%d] declares external/non-BIN URI %q (only self-contained GLB BIN chunk is allowed)", ErrInvalidGLB, i, buf.URI)
		}
		if buf.ByteLength < 0 || (binChunkCount > 0 && uint32(buf.ByteLength) > binChunkLen) {
			return nil, fmt.Errorf("%w: buffer[%d] byteLength %d exceeds BIN chunk length %d", ErrInvalidGLB, i, buf.ByteLength, binChunkLen)
		}
	}
	for i, img := range root.Images {
		uri := strings.TrimSpace(img.URI)
		if uri != "" {
			lower := strings.ToLower(uri)
			if !strings.HasPrefix(lower, "data:image/png;base64,") && !strings.HasPrefix(lower, "data:image/jpeg;base64,") {
				return nil, fmt.Errorf("%w: image[%d] declares disallowed URI %q (external/file URIs forbidden)", ErrInvalidGLB, i, uri)
			}
		} else if img.BufferView == nil {
			return nil, fmt.Errorf("%w: image[%d] has neither embedded data URI nor bufferView", ErrInvalidGLB, i)
		}
	}

	if len(root.Nodes) > MaxGLBNodes {
		return nil, fmt.Errorf("%w: node count %d exceeds limit %d", ErrInvalidGLB, len(root.Nodes), MaxGLBNodes)
	}
	if len(root.Meshes) > MaxGLBMeshes {
		return nil, fmt.Errorf("%w: mesh count %d exceeds limit %d", ErrInvalidGLB, len(root.Meshes), MaxGLBMeshes)
	}
	if len(root.Materials) > MaxGLBMaterials {
		return nil, fmt.Errorf("%w: material count %d exceeds limit %d", ErrInvalidGLB, len(root.Materials), MaxGLBMaterials)
	}
	if len(root.Images) > MaxGLBTextures || len(root.Textures) > MaxGLBTextures {
		return nil, fmt.Errorf("%w: texture/image count exceeds limit %d", ErrInvalidGLB, MaxGLBTextures)
	}

	totalVerts := 0
	for _, m := range root.Meshes {
		for _, prim := range m.Primitives {
			if posAcc, ok := prim.Attributes["POSITION"]; ok && posAcc >= 0 && posAcc < len(root.Accessors) {
				if root.Accessors[posAcc].Count > 0 {
					totalVerts += root.Accessors[posAcc].Count
				}
			}
		}
	}
	if totalVerts > MaxGLBTotalVertices {
		return nil, fmt.Errorf("%w: total vertex count %d exceeds limit %d", ErrInvalidGLB, totalVerts, MaxGLBTotalVertices)
	}

	seenNames := make(map[string]bool)
	var nodeNames []string
	for _, n := range root.Nodes {
		name := strings.TrimSpace(n.Name)
		if name != "" && !seenNames[name] {
			seenNames[name] = true
			nodeNames = append(nodeNames, name)
		}
	}

	sum := sha256.Sum256(data)
	return &GLBInspection{
		SizeBytes:     int64(len(data)),
		SHA256:        hex.EncodeToString(sum[:]),
		Version:       version,
		AssetVersion:  root.Asset.Version,
		Generator:     root.Asset.Generator,
		NodeCount:     len(root.Nodes),
		MeshCount:     len(root.Meshes),
		MaterialCount: len(root.Materials),
		TextureCount:  len(root.Textures),
		VertexCount:   totalVerts,
		NodeNames:     nodeNames,
		SelfContained: true,
	}, nil
}
