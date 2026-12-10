package protocol

import "testing"

func TestBuildEndpointURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		mode    URLMode
		spec    EndpointSpec
		want    string
		wantErr bool
	}{
		{
			name:    "root mode clean host",
			baseURL: "https://api.openai.com",
			mode:    ModeRoot,
			spec:    OpenAIChatEndpoint,
			want:    "https://api.openai.com/v1/chat/completions",
		},
		{
			name:    "root mode trailing slash",
			baseURL: "https://api.openai.com/",
			mode:    ModeRoot,
			spec:    OpenAIChatEndpoint,
			want:    "https://api.openai.com/v1/chat/completions",
		},
		{
			name:    "root mode with reverse proxy prefix",
			baseURL: "https://gateway.example.com/openai",
			mode:    ModeRoot,
			spec:    OpenAIChatEndpoint,
			want:    "https://gateway.example.com/openai/v1/chat/completions",
		},
		{
			name:    "prefix mode avoids duplicate v1",
			baseURL: "https://api.deepseek.com/v1",
			mode:    ModePrefix,
			spec:    OpenAIChatEndpoint,
			want:    "https://api.deepseek.com/v1/chat/completions",
		},
		{
			name:    "prefix mode with trailing slash",
			baseURL: "https://api.example.com/api/v1/",
			mode:    ModePrefix,
			spec:    OpenAIChatEndpoint,
			want:    "https://api.example.com/api/v1/chat/completions",
		},
		{
			name:    "custom mode keeps exact endpoint",
			baseURL: "https://custom.example.com/deployments/gpt4/chat?api-version=2024-06-01",
			mode:    ModeCustom,
			spec:    OpenAIChatEndpoint,
			want:    "https://custom.example.com/deployments/gpt4/chat?api-version=2024-06-01",
		},
		{
			name:    "rejects non-http scheme",
			baseURL: "file:///etc/passwd",
			mode:    ModeRoot,
			spec:    OpenAIChatEndpoint,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildEndpointURL(tc.baseURL, tc.mode, tc.spec)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuildModelEndpointURL(t *testing.T) {
	got, err := BuildModelEndpointURL("https://generativelanguage.googleapis.com", ModeRoot, GeminiStreamEndpoint, "gemini-2.5-flash")
	if err != nil {
		t.Fatalf("gemini root: %v", err)
	}
	want := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:streamGenerateContent"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	falGot, err := BuildModelEndpointURL("https://queue.fal.run", ModeRoot, FalQueueEndpoint, "fal-ai/flux/dev")
	if err != nil {
		t.Fatalf("fal root: %v", err)
	}
	falWant := "https://queue.fal.run/fal-ai/flux/dev"
	if falGot != falWant {
		t.Fatalf("got %q, want %q", falGot, falWant)
	}
}
