package blender

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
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
	binary.LittleEndian.PutUint32(out[0:4], 0x46546C67) // glTF
	binary.LittleEndian.PutUint32(out[4:8], 2)
	binary.LittleEndian.PutUint32(out[8:12], uint32(totalLen))
	binary.LittleEndian.PutUint32(out[12:16], uint32(len(jsonRaw)))
	binary.LittleEndian.PutUint32(out[16:20], 0x4E4F534A) // JSON
	copy(out[20:20+len(jsonRaw)], jsonRaw)
	if len(binPad) > 0 {
		off := 20 + len(jsonRaw)
		binary.LittleEndian.PutUint32(out[off:off+4], uint32(len(binPad)))
		binary.LittleEndian.PutUint32(out[off+4:off+8], 0x004E4942) // BIN
		copy(out[off+8:], binPad)
	}
	return out
}

func TestValidateGLB_PositiveAndSecurityNegatives(t *testing.T) {
	validGLB := buildMinimalTestGLB(t, map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "Canvloom-Test"},
		"nodes": []map[string]any{
			{"name": "part-housing-shell"},
			{"name": "part-optical-lens"},
			{"name": "part-main-soc"},
			{"name": "part-battery-pack"},
		},
		"meshes":    []map[string]any{{"name": "mesh0", "primitives": []map[string]any{{"attributes": map[string]any{"POSITION": 0}}}}},
		"accessors": []map[string]any{{"count": 24}},
		"materials": []map[string]any{{"name": "mat0"}},
		"buffers":   []map[string]any{{"byteLength": 16}},
	}, make([]byte, 16))

	insp, err := asset.ValidateGLB(validGLB)
	if err != nil {
		t.Fatalf("expected valid GLB to pass, got %v", err)
	}
	if insp.NodeCount != 4 || insp.VertexCount != 24 || !insp.SelfContained || len(insp.NodeNames) != 4 {
		t.Fatalf("unexpected GLB inspection: %+v", insp)
	}

	// Negative 1: corrupted / truncated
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

	// Negative 4: unsupported extensionsRequired
	extReqGLB := buildMinimalTestGLB(t, map[string]any{
		"asset":              map[string]any{"version": "2.0"},
		"extensionsRequired": []string{"KHR_draco_mesh_compression"},
	}, nil)
	if _, err := asset.ValidateGLB(extReqGLB); err == nil {
		t.Fatalf("expected extensionsRequired to be rejected in self-contained GLB profile")
	}

	// Negative 5: node count limit exceeded
	tooManyNodes := make([]map[string]any, asset.MaxGLBNodes+1)
	for i := range tooManyNodes {
		tooManyNodes[i] = map[string]any{"name": "n"}
	}
	overNodesGLB := buildMinimalTestGLB(t, map[string]any{
		"asset": map[string]any{"version": "2.0"},
		"nodes": tooManyNodes,
	}, nil)
	if _, err := asset.ValidateGLB(overNodesGLB); err == nil {
		t.Fatalf("expected oversized node count to be rejected")
	}
}

func TestBlenderWorker_DeclarativeSpecAndUnavailableDegradation(t *testing.T) {
	// Reject non-whitelisted template
	if err := ValidateSpec(ParametricAssemblySpec{
		TemplateID: "arbitrary_python_eval",
		Parts: []ParametricPartSpec{{
			ID: "p1", Shape: "rounded_box", Dimensions: [3]float64{1, 1, 1}, ColorHex: "#FFFFFF",
		}},
	}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for non-whitelisted template, got %v", err)
	}

	// Reject duplicate part IDs
	if err := ValidateSpec(ParametricAssemblySpec{
		TemplateID: TemplateB01SmartHardware,
		Parts: []ParametricPartSpec{
			{ID: "part-a", Shape: "rounded_box", Dimensions: [3]float64{1, 1, 1}, ColorHex: "#FFFFFF"},
			{ID: "part-a", Shape: "cylinder", Dimensions: [3]float64{1, 1, 1}, ColorHex: "#FFFFFF"},
		},
	}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for duplicate part IDs, got %v", err)
	}

	// Disable extension -> ExportAssemblyGLB must honestly return ErrBlenderDisabled
	w := NewWorker()
	disabled := false
	st, err := w.Configure(context.Background(), &disabled, nil)
	if err != nil || st.Available || st.Reason != "extension_disabled" {
		t.Fatalf("expected disabled status, got st=%+v err=%v", st, err)
	}
	_, err = w.ExportAssemblyGLB(context.Background(), ParametricAssemblySpec{
		TemplateID: TemplateB01SmartHardware,
		Parts:      []ParametricPartSpec{{ID: "part-housing-shell", Shape: "rounded_box", Dimensions: [3]float64{1, 1, 1}, ColorHex: "#334155"}},
	})
	if !errors.Is(err, ErrBlenderDisabled) {
		t.Fatalf("expected ErrBlenderDisabled, got %v", err)
	}
}
