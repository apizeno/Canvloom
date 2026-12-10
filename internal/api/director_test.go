package api

import (
	"testing"
)

func TestParseClarifyJSONWithFences(t *testing.T) {
	raw := "```json\n{\"summary\":\"雨夜赛博朋克街头\",\"questions\":[{\"id\":\"q1\",\"question\":\"画面风格？\",\"options\":[\"电影写实\",\"日系动画\"]}]}\n```"
	parsed, err := parseClarifyJSON(raw)
	if err != nil {
		t.Fatalf("parseClarifyJSON: %v", err)
	}
	if parsed.Summary != "雨夜赛博朋克街头" || len(parsed.Questions) != 1 || len(parsed.Questions[0].Options) != 2 {
		t.Fatalf("unexpected parsed result: %+v", parsed)
	}
}
