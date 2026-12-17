package version

import (
	"strings"
	"testing"
)

func TestCurrentDevAndReleaseFormatting(t *testing.T) {
	origVer, origCommit, origDate, origChan := Version, GitCommit, BuildDate, BuildChannel
	defer func() {
		Version, GitCommit, BuildDate, BuildChannel = origVer, origCommit, origDate, origChan
	}()

	// 1. Dev build with explicit commit
	Version = "0.5.0"
	GitCommit = "3b0af3dcc285805ab1134952c398b77a501e95cc"
	BuildDate = "2026-12-17T00:00:00Z"
	BuildChannel = "dev"
	info := Current()
	if info.IsRelease {
		t.Fatalf("expected dev build IsRelease=false")
	}
	if info.Version != "0.5.0" || info.FullVersion != "0.5.0-dev+3b0af3dcc285" {
		t.Fatalf("unexpected dev info: %+v", info)
	}
	if !strings.Contains(info.String(), "0.5.0-dev+3b0af3dcc285") {
		t.Fatalf("unexpected CLI string: %s", info.String())
	}

	// 2. Release build
	BuildChannel = "release"
	rel := Current()
	if !rel.IsRelease || rel.FullVersion != "0.5.0" {
		t.Fatalf("unexpected release info: %+v", rel)
	}

	// 3. No-Git fallback environment (explicitly empty commit & date)
	GitCommit = ""
	BuildDate = ""
	BuildChannel = ""
	noGit := Current()
	if noGit.Version != "0.5.0" || noGit.BuildChannel != "dev" {
		t.Fatalf("unexpected no-git fallback: %+v", noGit)
	}
	if noGit.GitCommit == "" || noGit.BuildDate == "" {
		t.Fatalf("expected non-empty fallback commit/date, got %+v", noGit)
	}
}
