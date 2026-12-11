package spec

import "testing"

func TestParseSpecJSON_Valid(t *testing.T) {
	raw := "```json\n" + `{
  "title": "Optical Core Breakdown",
  "intent": {"type": "product-explainer", "objective": "Show optical lens & NPU"},
  "canvas": {"duration": 8},
  "artDirection": {
    "concept": "Precision industrial cutaway",
    "palette": ["#0B1014", "#E2E8F0", "#10B981"],
    "typography": "Clean technical sans",
    "composition": "Centered hero subject",
    "motionLanguage": "Mechanical inertia & staggered reveal"
  },
  "scenes": [
    {"id": "s01", "start": 0, "end": 2.5, "purpose": "Establish subject", "visual": "Silhouette emerges", "engine": "gsap-svg"},
    {"id": "s02", "start": 2.5, "end": 6.0, "purpose": "Explode layers", "visual": "4 layers separate", "engine": "gsap-svg"},
    {"id": "s03", "start": 6.0, "end": 8.0, "purpose": "Resolve", "visual": "Final lockup", "engine": "gsap-html"}
  ]
}` + "\n```"

	sp, err := ParseSpecJSON(raw, 8, "16:9")
	if err != nil {
		t.Fatalf("expected valid spec, got error: %v", err)
	}
	if sp.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("expected schemaVersion %q, got %q", CurrentSchemaVersion, sp.SchemaVersion)
	}
	if sp.Canvas.Width != 1920 || sp.Canvas.Height != 1080 {
		t.Fatalf("expected 1920x1080, got %dx%d", sp.Canvas.Width, sp.Canvas.Height)
	}
	if len(sp.Scenes) != 3 {
		t.Fatalf("expected 3 scenes, got %d", len(sp.Scenes))
	}
}

func TestParseSpecJSON_RejectsInvalidEngine(t *testing.T) {
	raw := `{"title":"Bad","canvas":{"duration":8},"scenes":[{"id":"s01","start":0,"end":4,"engine":"after-effects"}]}`
	if _, err := ParseSpecJSON(raw, 8, "16:9"); err == nil {
		t.Fatalf("expected error for unsupported engine")
	}
}
