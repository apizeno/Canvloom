package api

import "testing"

func TestParseAgentPlanJSON_SanitizesAndExtracts(t *testing.T) {
	raw := "```json\n" + `{
  "title": "Hand-Pour Coffee Promo",
  "summary": "3-shot product promo with voiceover",
  "styleGuide": "Warm morning rim light, 85mm shallow DOF",
  "nodes": [
    {"id": "script", "type": "textGen", "label": "Storyboard Brief", "prompt": "Write brief"},
    {"id": "shot1", "type": "imageGen", "label": "Shot 1", "prompt": "Pour-over kettle"},
    {"id": "vid1", "type": "videoGen", "label": "Shot 1 Motion", "prompt": "Slow dolly"},
    {"id": "vo", "type": "audioGen", "label": "Voiceover", "prompt": "Fresh morning aroma"},
    {"id": "bad", "type": "unknownType", "label": "Ignore me", "prompt": "x"}
  ],
  "edges": [
    {"source": "script", "target": "shot1"},
    {"source": "shot1", "target": "vid1"},
    {"source": "script", "target": "vo"},
    {"source": "shot1", "target": "shot1"},
    {"source": "script", "target": "bad"}
  ]
}` + "\n```"

	plan, err := parseAgentPlanJSON(raw, "9:16")
	if err != nil {
		t.Fatalf("parseAgentPlanJSON error: %v", err)
	}
	if plan.Title != "Hand-Pour Coffee Promo" {
		t.Fatalf("unexpected title %q", plan.Title)
	}
	if len(plan.Nodes) != 4 {
		t.Fatalf("expected 4 valid nodes, got %d", len(plan.Nodes))
	}
	if len(plan.Edges) != 3 {
		t.Fatalf("expected 3 valid edges (self-loop & invalid target stripped), got %d", len(plan.Edges))
	}
	if plan.Nodes[2].AspectRatio != "9:16" {
		t.Fatalf("expected default aspectRatio 9:16 on videoGen, got %q", plan.Nodes[2].AspectRatio)
	}
	if plan.Nodes[3].Voice != "nova" {
		t.Fatalf("expected default voice nova on audioGen, got %q", plan.Nodes[3].Voice)
	}
}
