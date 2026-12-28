package version

import (
	"encoding/base64"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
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
	// Recognize Go pseudo-versions before applying the Git-specific revision checks.
	pseudoVersion = regexp.MustCompile("^v[0-9]+\\.(0\\.0-|[0-9]+\\.[0-9]+-([0-9A-Za-z.-]+\\.)?0\\.)" +
		"(?P<timestamp>[0-9]{14})-(?P<revision>[A-Za-z0-9]+)(\\+" + buildID + "(\\." + buildID + ")*)?$")
	commitHash        = regexp.MustCompile("^[0-9a-fA-F]{7,64}$")
	gitPseudoRevision = regexp.MustCompile("^[0-9a-f]{12}$")
	zeroPatchPseudo   = regexp.MustCompile("^v" + number + "[.]" + number + "[.]0-0[.]")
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
		if revision := modulePseudoRevision(info.Main); revision != "" {
			return "mdfmt dev (" + revision[:7] + ")"
		}
	}
	return "mdfmt dev (unknown)"
}

func modulePseudoRevision(module debug.Module) string {
	if module.Path != "github.com/i9wa4/markdown-formatter" || module.Replace != nil {
		return ""
	}
	hash, found := strings.CutPrefix(module.Sum, "h1:")
	digest, err := base64.StdEncoding.Strict().DecodeString(hash)
	if !found || err != nil || len(digest) != 32 || base64.StdEncoding.EncodeToString(digest) != hash {
		return ""
	}
	if _, suffix, found := strings.Cut(module.Version, "+"); found && suffix != "incompatible" {
		return ""
	}
	match := pseudoVersion.FindStringSubmatch(module.Version)
	if match == nil || !semver.MatchString(module.Version) || zeroPatchPseudo.MatchString(module.Version) {
		return ""
	}
	if _, err := time.Parse("20060102150405", match[pseudoVersion.SubexpIndex("timestamp")]); err != nil {
		return ""
	}
	revision := match[pseudoVersion.SubexpIndex("revision")]
	if !gitPseudoRevision.MatchString(revision) {
		return ""
	}
	return revision
}

func isTag(version string) bool {
	return semver.MatchString(version) && !strings.HasSuffix(version, "+dirty") && !pseudoVersion.MatchString(version)
}
