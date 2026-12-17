package canvloom

import _ "embed"

// EmbeddedVersion holds the canonical application version from the repository root VERSION file.
//
//go:embed VERSION
var EmbeddedVersion string
