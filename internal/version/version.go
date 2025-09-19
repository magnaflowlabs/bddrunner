package version

import (
	"fmt"
	"runtime"
)

// Version information
var (
	Version   string
	Commit    string
	BuildTags string
	AppName   string
)

// GetVersion returns version information
func GetVersion() string {
	if Version == "" {
		Version = "dev"
	}
	if Commit == "" {
		Commit = "unknown"
	}
	if AppName == "" {
		AppName = "bddrunner"
	}

	return fmt.Sprintf("%s version %s (commit: %s, build: %s, go: %s)",
		AppName, Version, Commit, BuildTags, runtime.Version())
}

// GetShortVersion returns short version information
func GetShortVersion() string {
	if Version == "" {
		Version = "dev"
	}
	return fmt.Sprintf("%s %s", AppName, Version)
}
