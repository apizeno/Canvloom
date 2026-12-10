package protocol

import (
	"errors"
	"testing"
)

func TestValidateOutboundURL(t *testing.T) {
	// Always block metadata and file:// even when allowPrivate=true.
	if err := ValidateOutboundURL("http://169.254.169.254/latest/meta-data/", true); !errors.Is(err, ErrBlockedOutboundTarget) {
		t.Fatalf("expected metadata IP blocked, got %v", err)
	}
	if err := ValidateOutboundURL("file:///etc/passwd", true); !errors.Is(err, ErrBlockedOutboundTarget) {
		t.Fatalf("expected file:// blocked, got %v", err)
	}

	// Private/loopback allowed when allowPrivate=true (local Ollama), blocked when false (public server).
	if err := ValidateOutboundURL("http://127.0.0.1:11434/v1/chat/completions", true); err != nil {
		t.Fatalf("expected localhost allowed in local mode, got %v", err)
	}
	if err := ValidateOutboundURL("http://127.0.0.1:11434/v1/chat/completions", false); !errors.Is(err, ErrBlockedOutboundTarget) {
		t.Fatalf("expected localhost blocked in strict mode, got %v", err)
	}
	if err := ValidateOutboundURL("https://api.openai.com/v1/chat/completions", false); err != nil {
		t.Fatalf("expected public https allowed, got %v", err)
	}
}
