package version

import (
	"fmt"
	"runtime"
)

var (
	// Version is the application version (semantic versioning)
	// Can be overridden at build time with: -ldflags "-X mondayshortener/version.Version=1.0.0"
	Version = "0.1.0"

	// BuildDate is the build date (set at build time via ldflags)
	// Example: -ldflags "-X mondayshortener/version.BuildDate=$(date '+%Y-%m-%d %H:%M:%S')"
	BuildDate = "dev"

	// GitCommit is the git commit hash (set at build time via ldflags)
	// Example: -ldflags "-X mondayshortener/version.GitCommit=$(git rev-parse --short HEAD)"
	GitCommit = "dev"

	// GoVersion is the Go version used to build
	GoVersion = runtime.Version()
)

// Info holds version information
type Info struct {
	Version   string `json:"version"`
	BuildDate string `json:"build_date"`
	GitCommit string `json:"git_commit"`
	GoVersion string `json:"go_version"`
}

// Get returns version information
func Get() Info {
	return Info{
		Version:   Version,
		BuildDate: BuildDate,
		GitCommit: GitCommit,
		GoVersion: GoVersion,
	}
}

// String returns a formatted version string
func String() string {
	return fmt.Sprintf("Monday Shortener %s (built %s, commit %s, %s)",
		Version, BuildDate, GitCommit, GoVersion)
}
