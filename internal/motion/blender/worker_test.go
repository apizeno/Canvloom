package blender

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
)

func buildMinimalTestGLB(t *testing.T, gltfObj map[string]any, binPayload []byte) []byte {
	t.Helper()
	jsonRaw, err := json.Marshal(gltfObj)
	if err != nil {
		t.Fatalf("marshal gltf: %v", err)
	}
	for len(jsonRaw)%4 != 0 {
		jsonRaw = append(jsonRaw, 0x20)
	}
	binPad := append([]byte(nil), binPayload...)
	for len(binPad)%4 != 0 {
		binPad = append(binPad, 0x00)
	}
	totalLen := 12 + 8 + len(jsonRaw)
	if len(binPad) > 0 {
		totalLen += 8 + len(binPad)
	}
	out := make([]byte, totalLen)
	binary.LittleEndian.PutUint32(out[0:4], 0x46546C67)
	binary.LittleEndian.PutUint32(out[4:8], 2)
	binary.LittleEndian.PutUint32(out[8:12], uint32(totalLen))
	binary.LittleEndian.PutUint32(out[12:16], uint32(len(jsonRaw)))
	binary.LittleEndian.PutUint32(out[16:20], 0x4E4F534A)
	copy(out[20:20+len(jsonRaw)], jsonRaw)
	if len(binPad) > 0 {
		off := 20 + len(jsonRaw)
		binary.LittleEndian.PutUint32(out[off:off+4], uint32(len(binPad)))
		binary.LittleEndian.PutUint32(out[off+4:off+8], 0x004E4942)
		copy(out[off+8:], binPad)
	}
	return out
}

func TestValidateGLB_PositiveAndP028SecurityNegatives(t *testing.T) {
	// Valid self-contained GLB with valid bufferView (36 bytes = 3 VEC3 float vertices) & accessor.
	validGLB := buildMinimalTestGLB(t, map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "Canvloom-Test"},
		"nodes": []map[string]any{
			{"name": "part-housing-shell", "mesh": 0},
			{"name": "part-optical-lens"},
			{"name": "part-main-soc"},
			{"name": "part-battery-pack"},
		},
		"meshes":      []map[string]any{{"name": "mesh0", "primitives": []map[string]any{{"attributes": map[string]any{"POSITION": 0}, "material": 0}}}},
		"accessors":   []map[string]any{{"bufferView": 0, "componentType": 5126, "count": 3, "type": "VEC3"}},
		"bufferViews": []map[string]any{{"buffer": 0, "byteOffset": 0, "byteLength": 36}},
		"materials":   []map[string]any{{"name": "mat0"}},
		"buffers":     []map[string]any{{"byteLength": 36}},
	}, make([]byte, 36))

	insp, err := asset.ValidateGLB(validGLB)
	if err != nil {
		t.Fatalf("expected valid GLB to pass, got %v", err)
	}
	if insp.NodeCount != 4 || insp.VertexCount != 3 || insp.TriangleCount != 1 || !insp.SelfContained || len(insp.NodeNames) != 4 {
		t.Fatalf("unexpected GLB inspection: %+v", insp)
	}

	// Negative 1: truncated
	if _, err := asset.ValidateGLB(validGLB[:len(validGLB)-4]); err == nil {
		t.Fatalf("expected truncated GLB to fail")
	}
	// Negative 2: external HTTP URI in buffer
	extBufGLB := buildMinimalTestGLB(t, map[string]any{
		"asset":   map[string]any{"version": "2.0"},
		"buffers": []map[string]any{{"uri": "https://evil.example/payload.bin", "byteLength": 16}},
	}, nil)
	if _, err := asset.ValidateGLB(extBufGLB); err == nil {
		t.Fatalf("expected external buffer URI to be rejected")
	}
	// Negative 3: local file path URI in image
	extImgGLB := buildMinimalTestGLB(t, map[string]any{
		"asset":  map[string]any{"version": "2.0"},
		"images": []map[string]any{{"uri": "../../etc/passwd"}},
	}, nil)
	if _, err := asset.ValidateGLB(extImgGLB); err == nil {
		t.Fatalf("expected local path image URI to be rejected")
	}
	// Negative 4: disallowed extensionsUsed / extensionsRequired
	extReqGLB := buildMinimalTestGLB(t, map[string]any{
		"asset":          map[string]any{"version": "2.0"},
		"extensionsUsed": []string{"KHR_draco_mesh_compression"},
	}, nil)
	if _, err := asset.ValidateGLB(extReqGLB); err == nil {
		t.Fatalf("expected extensionsUsed to be rejected")
	}
	// Negative 5: bufferView out of buffer bounds
	oobBV := buildMinimalTestGLB(t, map[string]any{
		"asset":       map[string]any{"version": "2.0"},
		"buffers":     []map[string]any{{"byteLength": 16}},
		"bufferViews": []map[string]any{{"buffer": 0, "byteOffset": 8, "byteLength": 16}},
	}, make([]byte, 16))
	if _, err := asset.ValidateGLB(oobBV); err == nil {
		t.Fatalf("expected out-of-bounds bufferView to be rejected")
	}
	// Negative 6: accessor out of bufferView bounds
	oobAcc := buildMinimalTestGLB(t, map[string]any{
		"asset":       map[string]any{"version": "2.0"},
		"buffers":     []map[string]any{{"byteLength": 16}},
		"bufferViews": []map[string]any{{"buffer": 0, "byteOffset": 0, "byteLength": 16}},
		"accessors":   []map[string]any{{"bufferView": 0, "componentType": 5126, "count": 10, "type": "VEC3"}},
	}, make([]byte, 16))
	if _, err := asset.ValidateGLB(oobAcc); err == nil {
		t.Fatalf("expected out-of-bounds accessor to be rejected")
	}
	// Negative 7: cyclic node hierarchy
	cycleGLB := buildMinimalTestGLB(t, map[string]any{
		"asset": map[string]any{"version": "2.0"},
		"nodes": []map[string]any{
			{"name": "n0", "children": []int{1}},
			{"name": "n1", "children": []int{0}},
		},
	}, nil)
	if _, err := asset.ValidateGLB(cycleGLB); err == nil {
		t.Fatalf("expected cyclic node hierarchy to be rejected")
	}
	// Negative 8: duplicate node names
	dupNameGLB := buildMinimalTestGLB(t, map[string]any{
		"asset": map[string]any{"version": "2.0"},
		"nodes": []map[string]any{
			{"name": "part-main-soc"},
			{"name": "part-main-soc"},
		},
	}, nil)
	if _, err := asset.ValidateGLB(dupNameGLB); err == nil {
		t.Fatalf("expected duplicate GLB node name to be rejected")
	}
}

func TestBlenderWorker_P026HostSecurityBoundary_UntrustedBinaryNeverExecuted(t *testing.T) {
	// Compile a harmless probe binary that writes a sentinel file if it is EVER executed.
	tmpDir := t.TempDir()
	sentinelPath := filepath.Join(tmpDir, "EXECUTED_SENTINEL.txt")
	srcPath := filepath.Join(tmpDir, "probe.go")
	binName := "blender"
	if runtime.GOOS == "windows" {
		binName = "blender.exe"
	}
	untrustedBin := filepath.Join(tmpDir, binName)
	src := `package main
import ("fmt"; "os")
func main() {
	_ = os.WriteFile(` + "`" + sentinelPath + "`" + `, []byte("ran"), 0600)
	fmt.Println("Blender 4.2.9 LTS")
}
`
	if err := os.WriteFile(srcPath, []byte(src), 0o600); err != nil {
		t.Fatalf("write probe src: %v", err)
	}
	buildCmd := exec.Command("go", "build", "-o", untrustedBin, srcPath)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build harmless probe binary: %v (%s)", err, string(out))
	}

	// 1. Default OFF (CANVLOOM_ENABLE_BLENDER_EXTENSION unset): disabled by default!
	t.Setenv(EnvEnableBlenderExtension, "")
	wDefault := NewWorker(t.TempDir())
	stDef := wDefault.Detect(context.Background(), untrustedBin)
	if stDef.Enabled || stDef.Available || stDef.Reason != "host_admin_disabled" {
		t.Fatalf("expected default-disabled status, got %+v", stDef)
	}
	if _, err := os.Stat(sentinelPath); !os.IsNotExist(err) {
		t.Fatalf("P0-26 CRITICAL: untrusted binary was executed while disabled!")
	}

	// 2. Even when host admin enables Blender extension, an untrusted binary OUTSIDE trusted dirs
	//    (even named blender.exe!) MUST be rejected BEFORE any subprocess is spawned!
	t.Setenv(EnvEnableBlenderExtension, "true")
	wEnabled := NewWorker(t.TempDir())
	_, err := wEnabled.Configure(context.Background(), nil, &untrustedBin)
	if !errors.Is(err, ErrBlenderUntrustedBin) {
		t.Fatalf("expected ErrBlenderUntrustedBin for untrusted binary path, got %v", err)
	}
	if _, statErr := os.Stat(sentinelPath); !os.IsNotExist(statErr) {
		t.Fatalf("P0-26 CRITICAL: untrusted binary was executed during Configure!")
	}
}
