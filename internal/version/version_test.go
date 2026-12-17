package version

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestCurrentSingleSourceAndVCSMetadataAccuracy(t *testing.T) {
	origVer, origCommit, origDate, origChan, origReader := Version, GitCommit, BuildDate, BuildChannel, readBuildInfoFunc
	defer func() {
		Version, GitCommit, BuildDate, BuildChannel, readBuildInfoFunc = origVer, origCommit, origDate, origChan, origReader
	}()

	// 1. DefaultVersion comes directly from embedded root VERSION (0.5.0)
	Version = ""
	if got := DefaultVersion(); got != "0.5.0" {
		t.Fatalf("expected embedded DefaultVersion=0.5.0, got %q", got)
	}

	// 2. Even when GitCommit & BuildDate are injected via -ldflags, vcs.modified and vcs.time must still be read!
	readBuildInfoFunc = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{
			Settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "ignored-because-ldflags-set"},
				{Key: "vcs.time", Value: "2026-12-16T21:00:00Z"},
				{Key: "vcs.modified", Value: "true"},
			},
		}, true
	}
	GitCommit = "3b0af3dcc285805ab1134952c398b77a501e95cc"
	BuildDate = "2026-12-17T06:00:00Z"
	BuildChannel = "dev"

	info := Current()
	if !info.Dirty {
		t.Fatalf("expected Dirty=true from vcs.modified even when GitCommit & BuildDate are injected: %+v", info)
	}
	if info.CommitTime != "2026-12-16T21:00:00Z" || info.BuildDate != "2026-12-17T06:00:00Z" {
		t.Fatalf("expected distinct CommitTime and BuildDate, got %+v", info)
	}
	if info.FullVersion != "0.5.0-dev+3b0af3dcc285.dirty" {
		t.Fatalf("unexpected FullVersion: %q", info.FullVersion)
	}

	// 3. When BuildDate is NOT injected, BuildDate MUST stay "unknown" (never fabricated from vcs.time!)
	BuildDate = ""
	infoNoBuildDate := Current()
	if infoNoBuildDate.BuildDate != "unknown" {
		t.Fatalf("expected BuildDate='unknown' when not injected, got %q", infoNoBuildDate.BuildDate)
	}
	if infoNoBuildDate.CommitTime != "2026-12-16T21:00:00Z" {
		t.Fatalf("expected CommitTime from vcs.time, got %q", infoNoBuildDate.CommitTime)
	}

	// 4. Release validation: dirty release must fail ValidateRelease(); clean release must pass
	BuildChannel = "release"
	BuildDate = "2026-12-17T06:00:00Z"
	if err := Current().ValidateRelease(); err == nil {
		t.Fatalf("expected dirty release build to fail ValidateRelease()")
	}

	readBuildInfoFunc = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{
			Settings: []debug.BuildSetting{
				{Key: "vcs.time", Value: "2026-12-16T21:00:00Z"},
				{Key: "vcs.modified", Value: "false"},
			},
		}, true
	}
	cleanRel := Current()
	if err := cleanRel.ValidateRelease(); err != nil {
		t.Fatalf("expected clean release build to pass ValidateRelease(), got: %v", err)
	}
	if cleanRel.FullVersion != "0.5.0" || !cleanRel.IsRelease || cleanRel.Dirty {
		t.Fatalf("unexpected clean release info: %+v", cleanRel)
	}

	// 5. No-Git build environment (empty BuildInfo + empty ldflags)
	readBuildInfoFunc = func() (*debug.BuildInfo, bool) { return nil, false }
	GitCommit = ""
	BuildDate = ""
	BuildChannel = "dev"
	noGit := Current()
	if noGit.Version != "0.5.0" || noGit.GitCommit != "unknown" || noGit.CommitTime != "unknown" || noGit.BuildDate != "unknown" || noGit.Dirty {
		t.Fatalf("unexpected no-Git fallback info: %+v", noGit)
	}
	if !strings.Contains(noGit.String(), "0.5.0-dev") {
		t.Fatalf("unexpected CLI string: %s", noGit.String())
	}

	// 6. Release build with unknown commit must fail ValidateRelease()
	BuildChannel = "release"
	if err := Current().ValidateRelease(); err == nil {
		t.Fatalf("expected release build without GitCommit to fail ValidateRelease()")
	}
}
