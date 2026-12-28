package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// Version and Commit can be set by the build's linker flags.
var (
	Version = "dev"
	Commit  = "unknown"
)

const (
	number       = "(0|[1-9][0-9]*)"
	prereleaseID = "(" + number + "|[0-9]*[A-Za-z-][0-9A-Za-z-]*)"
	buildID      = "[0-9A-Za-z-]+"
)

var (
	semver = regexp.MustCompile("^v" + number + "\\." + number + "\\." + number +
		"(-" + prereleaseID + "(\\." + prereleaseID + ")*)?" +
		"(\\+" + buildID + "(\\." + buildID + ")*)?$")
	// A Go pseudo-version ends in a timestamp and the first 12 hex digits of a revision.
	pseudoVersion = regexp.MustCompile("^v[0-9]+\\.(0\\.0-|[0-9]+\\.[0-9]+-([0-9A-Za-z.-]+\\.)?0\\.)" +
		"[0-9]{14}-[0-9a-f]{12}(\\+" + buildID + "(\\." + buildID + ")*)?$")
	commitHash = regexp.MustCompile("^[0-9a-fA-F]{7,64}$")
)

// Line returns the user-facing version line without its final newline.
func Line() string {
	info, _ := debug.ReadBuildInfo()
	return line(Version, Commit, info)
}

func line(version, commit string, info *debug.BuildInfo) string {
	if isTag(version) {
		return "mdfmt " + version
	}
	if info != nil && isTag(info.Main.Version) {
		return "mdfmt " + info.Main.Version
	}
	if commitHash.MatchString(commit) {
		return "mdfmt dev (" + commit[:7] + ")"
	}
	if info != nil {
		for _, setting := range info.Settings {
			revision := setting.Value
			if setting.Key == "vcs.revision" && (len(revision) == 40 || len(revision) == 64) && commitHash.MatchString(revision) {
				return "mdfmt dev (" + revision[:7] + ")"
			}
		}
	}
	return "mdfmt dev (unknown)"
}

func isTag(version string) bool {
	return semver.MatchString(version) && !strings.HasSuffix(version, "+dirty") && !pseudoVersion.MatchString(version)
}
