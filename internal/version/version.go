package version

import (
	"errors"
	"fmt"
	"regexp"
	"runtime/debug"
	"strings"

	canvloom "github.com/apizeno/Canvloom"
)

// Build-time metadata variables, overridable via -ldflags "-X github.com/apizeno/Canvloom/internal/version.<Var>=...".
// When Version is left empty, Current() resolves directly from the embedded repository root VERSION file.
var (
	Version      = ""
	GitCommit    = ""
	BuildDate    = ""
	BuildChannel = "dev" // "dev" | "release"
)

var semverRe = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$`)

// readBuildInfoFunc is injectable for deterministic unit tests.
var readBuildInfoFunc = debug.ReadBuildInfo

// Info describes the resolved runtime build version and provenance metadata.
type Info struct {
	Version      string `json:"version"`
	FullVersion  string `json:"fullVersion"`
	GitCommit    string `json:"commit"`
	CommitTime   string `json:"commitTime"`
	BuildDate    string `json:"buildDate"`
	BuildChannel string `json:"buildChannel"`
	IsRelease    bool   `json:"isRelease"`
	Dirty        bool   `json:"dirty"`
}

// DefaultVersion returns the canonical version embedded from the repository root VERSION file.
func DefaultVersion() string {
	v := strings.TrimSpace(canvloom.EmbeddedVersion)
	if v == "" {
		return "0.0.0"
	}
	return v
}

// Current returns the resolved version metadata:
//   - Version defaults to the single-source root VERSION file (overridable via -ldflags).
//   - vcs.modified and vcs.time are always inspected from Go build info even when
//     GitCommit and BuildDate are injected via -ldflags.
//   - CommitTime (vcs.time) is kept strictly distinct from real BuildDate (-ldflags);
//     when BuildDate is not injected, it remains "unknown" rather than fabricating a timestamp.
//   - No-Git build environments degrade gracefully to "unknown".
func Current() Info {
	ver := strings.TrimSpace(Version)
	if ver == "" {
		ver = DefaultVersion()
	}

	commit := strings.TrimSpace(GitCommit)
	buildDate := strings.TrimSpace(BuildDate)
	commitTime := ""
	dirty := false

	if bi, ok := readBuildInfoFunc(); ok && bi != nil {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				if commit == "" && strings.TrimSpace(s.Value) != "" {
					commit = strings.TrimSpace(s.Value)
				}
			case "vcs.time":
				if strings.TrimSpace(s.Value) != "" {
					commitTime = strings.TrimSpace(s.Value)
				}
			case "vcs.modified":
				if s.Value == "true" {
					dirty = true
				}
			}
		}
	}

	if commit == "" {
		commit = "unknown"
	}
	if commitTime == "" {
		commitTime = "unknown"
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
		if dirty {
			full += ".dirty"
		}
	} else if dirty {
		full = fmt.Sprintf("%s+dirty", ver)
	}

	return Info{
		Version:      ver,
		FullVersion:  full,
		GitCommit:    commit,
		CommitTime:   commitTime,
		BuildDate:    buildDate,
		BuildChannel: channel,
		IsRelease:    isRelease,
		Dirty:        dirty,
	}
}

// ValidateRelease checks that a formal release build has valid SemVer, a known Git commit,
// and a clean (non-dirty) source tree.
func (i Info) ValidateRelease() error {
	if !i.IsRelease {
		return errors.New("not a release channel build")
	}
	if !semverRe.MatchString(i.Version) {
		return fmt.Errorf("invalid release SemVer: %q", i.Version)
	}
	if i.GitCommit == "" || i.GitCommit == "unknown" {
		return errors.New("release build requires a known Git commit SHA")
	}
	if i.Dirty {
		return errors.New("release build must not be built from a dirty working tree")
	}
	return nil
}

// String formats a concise human-readable version banner for CLI --version output.
func (i Info) String() string {
	return fmt.Sprintf("Canvloom %s (version=%s, commit=%s, commitTime=%s, built=%s, channel=%s, dirty=%t)",
		i.FullVersion, i.Version, i.GitCommit, i.CommitTime, i.BuildDate, i.BuildChannel, i.Dirty)
}
