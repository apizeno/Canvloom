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
	GLBMimeType          = "model/gltf-binary"
	glbMagic             = 0x46546C67 // "glTF"
	glbVersion2          = 2
	glbChunkTypeJSON     = 0x4E4F534A      // "JSON"
	glbChunkTypeBIN      = 0x004E4942      // "BIN\0"
	MaxGLBBytes          = 8 * 1024 * 1024 // 8 MiB — aligned with frontend sandboxMaterializer MAX_SINGLE_ASSET_BYTES
	MaxGLBNodes          = 256
	MaxGLBNodeDepth      = 32
	MaxGLBMeshes         = 128
	MaxGLBMaterials      = 64
	MaxGLBTextures       = 32
	MaxGLBTotalVertices  = 500_000
	MaxGLBTotalTriangles = 250_000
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
	MaxNodeDepth  int      `json:"maxNodeDepth"`
	MeshCount     int      `json:"meshCount"`
	MaterialCount int      `json:"materialCount"`
	TextureCount  int      `json:"textureCount"`
	VertexCount   int      `json:"vertexCount"`
	TriangleCount int      `json:"triangleCount"`
	NodeNames     []string `json:"nodeNames,omitempty"`
	SelfContained bool     `json:"selfContained"`
}

type gltfRoot struct {
	Asset struct {
		Version   string `json:"version"`
		Generator string `json:"generator"`
	} `json:"asset"`
	ExtensionsUsed     []string `json:"extensionsUsed"`
	ExtensionsRequired []string `json:"extensionsRequired"`
	Scenes             []struct {
		Name  string `json:"name"`
		Nodes []int  `json:"nodes"`
	} `json:"scenes"`
	Nodes []struct {
		Name     string `json:"name"`
		Mesh     *int   `json:"mesh"`
		Children []int  `json:"children"`
	} `json:"nodes"`
	Meshes []struct {
		Name       string `json:"name"`
		Primitives []struct {
			Attributes map[string]int `json:"attributes"`
			Indices    *int           `json:"indices"`
			Material   *int           `json:"material"`
			Mode       *int           `json:"mode"`
		} `json:"primitives"`
	} `json:"meshes"`
	Accessors []struct {
		BufferView    *int   `json:"bufferView"`
		ByteOffset    int    `json:"byteOffset"`
		ComponentType int    `json:"componentType"`
		Count         int    `json:"count"`
		Type          string `json:"type"`
	} `json:"accessors"`
	BufferViews []struct {
		Buffer     int `json:"buffer"`
		ByteOffset int `json:"byteOffset"`
		ByteLength int `json:"byteLength"`
		ByteStride int `json:"byteStride"`
	} `json:"bufferViews"`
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

func gltfComponentBytes(ct int) (int, bool) {
	switch ct {
	case 5120, 5121: // BYTE, UNSIGNED_BYTE
		return 1, true
	case 5122, 5123: // SHORT, UNSIGNED_SHORT
		return 2, true
	case 5125, 5126: // UNSIGNED_INT, FLOAT
		return 4, true
	default:
		return 0, false
	}
}

func gltfTypeComponents(t string) (int, bool) {
	switch t {
	case "SCALAR":
		return 1, true
	case "VEC2":
		return 2, true
	case "VEC3":
		return 3, true
	case "VEC4", "MAT2":
		return 4, true
	case "MAT3":
		return 9, true
	case "MAT4":
		return 16, true
	default:
		return 0, false
	}
}

// ValidateGLB performs strict structural, buffer/accessor bounds, hierarchy cycle/depth,
// extension allowlist, resource-limit, and zero-external-URI security validation on a binary glTF 2.0 (GLB) payload (P0-28).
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
	// Explicit extension allowlist: M4.5-C2 self-contained core glTF 2.0 profile allows zero extensions.
	if len(root.ExtensionsRequired) > 0 || len(root.ExtensionsUsed) > 0 {
		return nil, fmt.Errorf("%w: glTF extensions (used=%v, required=%v) are not permitted in M4.5-C2 core self-contained GLB profile", ErrInvalidGLB, root.ExtensionsUsed, root.ExtensionsRequired)
	}

	// Enforce strict self-contained policy on buffers and images.
	if len(root.Buffers) > 1 {
		return nil, fmt.Errorf("%w: at most 1 self-contained BIN buffer is permitted, got %d", ErrInvalidGLB, len(root.Buffers))
	}
	for i, buf := range root.Buffers {
		if strings.TrimSpace(buf.URI) != "" {
			return nil, fmt.Errorf("%w: buffer[%d] declares external/non-BIN URI %q (only self-contained GLB BIN chunk is allowed)", ErrInvalidGLB, i, buf.URI)
		}
		if buf.ByteLength < 0 || (binChunkCount == 0 && buf.ByteLength > 0) || (binChunkCount > 0 && uint32(buf.ByteLength) > binChunkLen) {
			return nil, fmt.Errorf("%w: buffer[%d] byteLength %d exceeds BIN chunk length %d", ErrInvalidGLB, i, buf.ByteLength, binChunkLen)
		}
	}

	// Validate bufferViews bounds strictly against buffers.
	for i, bv := range root.BufferViews {
		if bv.Buffer < 0 || bv.Buffer >= len(root.Buffers) {
			return nil, fmt.Errorf("%w: bufferView[%d] references out-of-range buffer %d", ErrInvalidGLB, i, bv.Buffer)
		}
		if bv.ByteOffset < 0 || bv.ByteLength <= 0 {
			return nil, fmt.Errorf("%w: bufferView[%d] has invalid offset/length (%d/%d)", ErrInvalidGLB, i, bv.ByteOffset, bv.ByteLength)
		}
		if uint64(bv.ByteOffset)+uint64(bv.ByteLength) > uint64(root.Buffers[bv.Buffer].ByteLength) {
			return nil, fmt.Errorf("%w: bufferView[%d] range [%d..%d] exceeds buffer[%d] byteLength %d", ErrInvalidGLB, i, bv.ByteOffset, bv.ByteOffset+bv.ByteLength, bv.Buffer, root.Buffers[bv.Buffer].ByteLength)
		}
	}

	// Validate accessors bounds strictly against bufferViews.
	for i, acc := range root.Accessors {
		if acc.Count <= 0 || acc.ByteOffset < 0 {
			return nil, fmt.Errorf("%w: accessor[%d] invalid count=%d byteOffset=%d", ErrInvalidGLB, i, acc.Count, acc.ByteOffset)
		}
		if acc.BufferView != nil {
			bvIdx := *acc.BufferView
			if bvIdx < 0 || bvIdx >= len(root.BufferViews) {
				return nil, fmt.Errorf("%w: accessor[%d] references out-of-range bufferView %d", ErrInvalidGLB, i, bvIdx)
			}
			compSize, okC := gltfComponentBytes(acc.ComponentType)
			numComp, okT := gltfTypeComponents(acc.Type)
			if !okC || !okT {
				return nil, fmt.Errorf("%w: accessor[%d] invalid componentType=%d or type=%q", ErrInvalidGLB, i, acc.ComponentType, acc.Type)
			}
			bv := root.BufferViews[bvIdx]
			elemSize := compSize * numComp
			stride := bv.ByteStride
			if stride == 0 {
				stride = elemSize
			}
			if stride < elemSize {
				return nil, fmt.Errorf("%w: accessor[%d] bufferView byteStride %d < element size %d", ErrInvalidGLB, i, stride, elemSize)
			}
			requiredBytes := uint64(acc.ByteOffset) + uint64(acc.Count-1)*uint64(stride) + uint64(elemSize)
			if requiredBytes > uint64(bv.ByteLength) {
				return nil, fmt.Errorf("%w: accessor[%d] requires %d bytes exceeding bufferView[%d] byteLength %d", ErrInvalidGLB, i, requiredBytes, bvIdx, bv.ByteLength)
			}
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
		} else if *img.BufferView < 0 || *img.BufferView >= len(root.BufferViews) {
			return nil, fmt.Errorf("%w: image[%d] references out-of-range bufferView %d", ErrInvalidGLB, i, *img.BufferView)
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

	// Validate meshes, primitive attribute/index/material references, vertex count, and triangle count.
	totalVerts := 0
	totalTris := 0
	for mi, m := range root.Meshes {
		for pi, prim := range m.Primitives {
			if prim.Material != nil && (*prim.Material < 0 || *prim.Material >= len(root.Materials)) {
				return nil, fmt.Errorf("%w: mesh[%d].primitive[%d] material index %d out of range", ErrInvalidGLB, mi, pi, *prim.Material)
			}
			for attrName, accIdx := range prim.Attributes {
				if accIdx < 0 || accIdx >= len(root.Accessors) {
					return nil, fmt.Errorf("%w: mesh[%d].primitive[%d] attribute %q accessor %d out of range", ErrInvalidGLB, mi, pi, attrName, accIdx)
				}
			}
			posCount := 0
			if posAcc, ok := prim.Attributes["POSITION"]; ok {
				posCount = root.Accessors[posAcc].Count
				totalVerts += posCount
			}
			mode := 4 // default TRIANGLES
			if prim.Mode != nil {
				mode = *prim.Mode
			}
			idxCount := posCount
			if prim.Indices != nil {
				if *prim.Indices < 0 || *prim.Indices >= len(root.Accessors) {
					return nil, fmt.Errorf("%w: mesh[%d].primitive[%d] indices accessor %d out of range", ErrInvalidGLB, mi, pi, *prim.Indices)
				}
				idxCount = root.Accessors[*prim.Indices].Count
			}
			switch mode {
			case 4: // TRIANGLES
				totalTris += idxCount / 3
			case 5, 6: // TRIANGLE_STRIP, TRIANGLE_FAN
				if idxCount >= 3 {
					totalTris += idxCount - 2
				}
			}
		}
	}
	if totalVerts > MaxGLBTotalVertices {
		return nil, fmt.Errorf("%w: total vertex count %d exceeds limit %d", ErrInvalidGLB, totalVerts, MaxGLBTotalVertices)
	}
	if totalTris > MaxGLBTotalTriangles {
		return nil, fmt.Errorf("%w: total triangle count %d exceeds limit %d", ErrInvalidGLB, totalTris, MaxGLBTotalTriangles)
	}

	// Validate node references, unique node names, cycle detection, and max hierarchy depth.
	seenNames := make(map[string]bool)
	var nodeNames []string
	for ni, n := range root.Nodes {
		if n.Mesh != nil && (*n.Mesh < 0 || *n.Mesh >= len(root.Meshes)) {
			return nil, fmt.Errorf("%w: node[%d] mesh index %d out of range", ErrInvalidGLB, ni, *n.Mesh)
		}
		for _, ch := range n.Children {
			if ch < 0 || ch >= len(root.Nodes) {
				return nil, fmt.Errorf("%w: node[%d] child index %d out of range", ErrInvalidGLB, ni, ch)
			}
		}
		name := strings.TrimSpace(n.Name)
		if name != "" {
			if seenNames[name] {
				return nil, fmt.Errorf("%w: duplicate GLB node name %q breaks deterministic part mapping", ErrInvalidGLB, name)
			}
			seenNames[name] = true
			nodeNames = append(nodeNames, name)
		}
	}
	for si, sc := range root.Scenes {
		for _, rn := range sc.Nodes {
			if rn < 0 || rn >= len(root.Nodes) {
				return nil, fmt.Errorf("%w: scene[%d] root node %d out of range", ErrInvalidGLB, si, rn)
			}
		}
	}

	// DFS cycle detection & max depth across node graph.
	// color: 0=unvisited, 1=visiting, 2=done
	color := make([]uint8, len(root.Nodes))
	maxDepth := 0
	var dfs func(u, depth int) error
	dfs = func(u, depth int) error {
		if depth > MaxGLBNodeDepth {
			return fmt.Errorf("%w: node hierarchy depth exceeds limit %d", ErrInvalidGLB, MaxGLBNodeDepth)
		}
		if depth > maxDepth {
			maxDepth = depth
		}
		color[u] = 1
		for _, ch := range root.Nodes[u].Children {
			if color[ch] == 1 {
				return fmt.Errorf("%w: cyclic node hierarchy detected involving node %d -> %d", ErrInvalidGLB, u, ch)
			}
			if err := dfs(ch, depth+1); err != nil {
				return err
			}
		}
		color[u] = 2
		return nil
	}
	for i := range root.Nodes {
		if color[i] == 0 {
			if err := dfs(i, 1); err != nil {
				return nil, err
			}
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
		MaxNodeDepth:  maxDepth,
		MeshCount:     len(root.Meshes),
		MaterialCount: len(root.Materials),
		TextureCount:  len(root.Textures),
		VertexCount:   totalVerts,
		TriangleCount: totalTris,
		NodeNames:     nodeNames,
		SelfContained: true,
	}, nil
}
