package version

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// Build-time metadata variables, overridable via -ldflags "-X github.com/apizeno/Canvloom/internal/version.<Var>=...".
// Version must stay synchronized with the repository root VERSION file (enforced by scripts/check_version_consistency.py).
var (
	Version      = "0.5.0"
	GitCommit    = ""
	BuildDate    = ""
	BuildChannel = "dev" // "dev" | "release"
)

// Info describes the resolved runtime build version and provenance metadata.
type Info struct {
	Version      string `json:"version"`
	FullVersion  string `json:"fullVersion"`
	GitCommit    string `json:"commit"`
	BuildDate    string `json:"buildDate"`
	BuildChannel string `json:"buildChannel"`
	IsRelease    bool   `json:"isRelease"`
}

// Current returns the resolved version metadata, gracefully falling back to
// Go VCS build info when available and "unknown" in no-Git build environments.
func Current() Info {
	ver := strings.TrimSpace(Version)
	if ver == "" {
		ver = "0.0.0"
	}

	commit := strings.TrimSpace(GitCommit)
	buildDate := strings.TrimSpace(BuildDate)
	modified := false

	if commit == "" || buildDate == "" {
		if bi, ok := debug.ReadBuildInfo(); ok {
			for _, s := range bi.Settings {
				switch s.Key {
				case "vcs.revision":
					if commit == "" && strings.TrimSpace(s.Value) != "" {
						commit = strings.TrimSpace(s.Value)
					}
				case "vcs.time":
					if buildDate == "" && strings.TrimSpace(s.Value) != "" {
						buildDate = strings.TrimSpace(s.Value)
					}
				case "vcs.modified":
					if s.Value == "true" {
						modified = true
					}
				}
			}
		}
	}

	if commit == "" {
		commit = "unknown"
	}
	if buildDate == "" {
		buildDate = "unknown"
	}

	channel := strings.ToLower(strings.TrimSpace(BuildChannel))
	if channel != "release" {
		channel = "dev"
	}
	isRelease := channel == "release"

	shortCommit := commit
	if len(shortCommit) > 12 && shortCommit != "unknown" {
		shortCommit = shortCommit[:12]
	}

	full := ver
	if !isRelease {
		if shortCommit != "unknown" {
			full = fmt.Sprintf("%s-dev+%s", ver, shortCommit)
		} else {
			full = fmt.Sprintf("%s-dev", ver)
		}
		if modified {
			full += ".dirty"
		}
	}

	return Info{
		Version:      ver,
		FullVersion:  full,
		GitCommit:    commit,
		BuildDate:    buildDate,
		BuildChannel: channel,
		IsRelease:    isRelease,
	}
}

// String formats a concise human-readable version banner for CLI --version output.
func (i Info) String() string {
	return fmt.Sprintf("Canvloom %s (version=%s, commit=%s, channel=%s, built=%s)",
		i.FullVersion, i.Version, i.GitCommit, i.BuildChannel, i.BuildDate)
}
